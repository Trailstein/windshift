package services

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"windshift/internal/database"
	"windshift/internal/models"
	"windshift/internal/repository"
)

// maxKnowledgeBasePageSources caps how many page sources one portal may
// wire into its knowledge base.
const maxKnowledgeBasePageSources = 20

// KnowledgePublicationService resolves which workspace pages are published
// through portal knowledge bases. A channel manager explicitly wires a
// workspace (or a sub-page subtree) into a portal's knowledge base via the
// channel config; the publication decision made there is the access
// decision — published pages are treated as publicly viewable and are not
// re-filtered through the per-page ACL.
type KnowledgePublicationService struct {
	db    database.Database
	pages *repository.PageRepository
}

// NewKnowledgePublicationService builds the publication resolver.
func NewKnowledgePublicationService(db database.Database) *KnowledgePublicationService {
	return &KnowledgePublicationService{
		db:    db,
		pages: repository.NewPageRepository(db),
	}
}

// PublishedSource is one wired page source with the portal that exposes it.
type PublishedSource struct {
	ChannelID   int
	PortalTitle string
	WorkspaceID int
	RootPageID  *int
}

// PublishedSources returns every page source wired into an enabled portal.
// Disabled portals stop publishing immediately.
func (s *KnowledgePublicationService) PublishedSources() ([]PublishedSource, error) {
	rows, err := s.db.Query(`SELECT id, config FROM channels WHERE type = 'portal' AND status = 'enabled'`)
	if err != nil {
		return nil, fmt.Errorf("list portal channels: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []PublishedSource
	for rows.Next() {
		var channelID int
		var configJSON string
		if err := rows.Scan(&channelID, &configJSON); err != nil {
			return nil, err
		}
		var config models.ChannelConfig
		if err := parseChannelConfig(configJSON, &config); err != nil {
			return nil, err
		}
		for _, src := range config.KnowledgeBasePageSources {
			out = append(out, PublishedSource{
				ChannelID:   channelID,
				PortalTitle: config.PortalTitle,
				WorkspaceID: src.WorkspaceID,
				RootPageID:  src.RootPageID,
			})
		}
	}
	return out, rows.Err()
}

// sourcesForWorkspace returns the enabled-portal sources that publish the
// given workspace.
func (s *KnowledgePublicationService) sourcesForWorkspace(workspaceID int) ([]PublishedSource, error) {
	all, err := s.PublishedSources()
	if err != nil {
		return nil, err
	}
	var out []PublishedSource
	for _, src := range all {
		if src.WorkspaceID == workspaceID {
			out = append(out, src)
		}
	}
	return out, nil
}

// PagePublication reports whether the page is published through enabled
// portal knowledge bases and which portals expose it.
func (s *KnowledgePublicationService) PagePublication(page *models.Page) (published bool, portals []string, err error) {
	sources, err := s.sourcesForWorkspace(page.WorkspaceID)
	if err != nil {
		return false, nil, err
	}
	rootIDs := make([]int, 0, len(sources))
	for _, src := range sources {
		if src.RootPageID != nil {
			rootIDs = append(rootIDs, *src.RootPageID)
		}
	}
	roots, err := s.livePublishedRoots(page.WorkspaceID, rootIDs)
	if err != nil {
		return false, nil, err
	}
	rootsByID := make(map[int]*models.Page, len(roots))
	for _, root := range roots {
		rootsByID[root.ID] = root
	}
	viewable := false
	var portalTitles []string
	seenPortals := map[int]bool{}
	for _, src := range sources {
		inScope := src.RootPageID == nil || pageInRootSubtree(page, rootsByID[*src.RootPageID])
		if !inScope {
			continue
		}
		viewable = true
		if !seenPortals[src.ChannelID] {
			seenPortals[src.ChannelID] = true
			portalTitles = append(portalTitles, src.PortalTitle)
		}
	}
	return viewable, portalTitles, nil
}

// livePublishedRoots resolves the wired root pages that still publish content:
// the root must exist, be unarchived, and live in the wired workspace. Shared
// by search and browse so both evaluate the same publication scope.
func (s *KnowledgePublicationService) livePublishedRoots(workspaceID int, rootIDs []int) ([]*models.Page, error) {
	if len(rootIDs) == 0 {
		return nil, nil
	}
	pages, err := s.pages.GetMetaByIDs(rootIDs)
	if err != nil {
		return nil, err
	}
	byID := make(map[int]*models.Page, len(pages))
	for i := range pages {
		page := pages[i]
		byID[page.ID] = &page
	}
	roots := make([]*models.Page, 0, len(rootIDs))
	seen := make(map[int]bool, len(rootIDs))
	for _, rootID := range rootIDs {
		if seen[rootID] {
			continue
		}
		seen[rootID] = true
		root := byID[rootID]
		if root == nil || root.ArchivedAt != nil || root.WorkspaceID != workspaceID {
			continue
		}
		roots = append(roots, root)
	}
	return roots, nil
}

// pageInRootSubtree reports whether page is root itself or a descendant of a
// live root row already loaded by livePublishedRoots.
func pageInRootSubtree(page, root *models.Page) bool {
	if root == nil || page == nil {
		return false
	}
	if page.ID == root.ID {
		return root.ArchivedAt == nil
	}
	if root.ArchivedAt != nil || page.WorkspaceID != root.WorkspaceID {
		return false
	}
	prefix := root.Path + strconv.Itoa(root.ID) + "/"
	return strings.HasPrefix(page.Path, prefix)
}

// pageInAnySubtree reports whether the page is one of the roots or a descendant
// of one, using the same path-prefix rule as pageInRootSubtree.
func pageInAnySubtree(page *models.Page, roots []*models.Page) bool {
	for _, root := range roots {
		if page.ID == root.ID {
			return true
		}
		prefix := root.Path + strconv.Itoa(root.ID) + "/"
		if strings.HasPrefix(page.Path, prefix) {
			return true
		}
	}
	return false
}

// PublishedPageHit is one search hit from published workspace pages.
type PublishedPageHit struct {
	PageID      int
	WorkspaceID int
	Title       string
	HeadingPath string
	Snippet     string
	Score       float64
}

// SearchPublishedPagesForPortal full-text searches the pages published by
// this portal's knowledge-base wiring and returns ranked hits. Only pages
// inside a wired workspace (and inside a wired subtree when the wiring
// names a root) match. Sources come from the given channel config so one
// portal never sees pages wired into a different portal.
func (s *KnowledgePublicationService) SearchPublishedPagesForPortal(config models.ChannelConfig, query string, limit int) ([]PublishedPageHit, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	sources := make([]PublishedSource, 0, len(config.KnowledgeBasePageSources))
	for _, src := range config.KnowledgeBasePageSources {
		sources = append(sources, PublishedSource{
			WorkspaceID: src.WorkspaceID,
			RootPageID:  src.RootPageID,
		})
	}
	if len(sources) == 0 {
		return nil, nil
	}

	// Group whole-workspace and subtree wirings per workspace so each
	// workspace is searched once. Ascending workspace order makes the limited
	// result set deterministic across sources, matching the browse listing.
	wholeWorkspaces := map[int]bool{}
	rootsByWorkspace := map[int][]int{}
	workspaceIDs := make([]int, 0, len(sources))
	seenWorkspaces := map[int]bool{}
	for _, src := range sources {
		if !seenWorkspaces[src.WorkspaceID] {
			seenWorkspaces[src.WorkspaceID] = true
			workspaceIDs = append(workspaceIDs, src.WorkspaceID)
		}
		if src.RootPageID == nil {
			wholeWorkspaces[src.WorkspaceID] = true
		} else {
			rootsByWorkspace[src.WorkspaceID] = append(rootsByWorkspace[src.WorkspaceID], *src.RootPageID)
		}
	}
	sort.Ints(workspaceIDs)

	rawLimit := limit * 3
	collected := make([]PublishedPageHit, 0, rawLimit)
	seen := map[int]bool{}
	appendHits := func(hits []repository.PageChunkSearchResult, workspaceID int, include func(page *models.Page) bool) error {
		pageIDs := make([]int, 0, len(hits))
		seenBatch := make(map[int]bool, len(hits))
		for _, hit := range hits {
			if seen[hit.PageID] || seenBatch[hit.PageID] {
				continue
			}
			seenBatch[hit.PageID] = true
			pageIDs = append(pageIDs, hit.PageID)
		}
		pages, err := s.pages.GetMetaByIDs(pageIDs)
		if err != nil {
			return err
		}
		pagesByID := make(map[int]*models.Page, len(pages))
		for i := range pages {
			page := pages[i]
			pagesByID[page.ID] = &page
		}
		for _, hit := range hits {
			if seen[hit.PageID] {
				continue
			}
			page := pagesByID[hit.PageID]
			if page == nil || page.ArchivedAt != nil || page.WorkspaceID != workspaceID || !include(page) {
				continue
			}
			seen[hit.PageID] = true
			collected = append(collected, PublishedPageHit{
				PageID:      hit.PageID,
				WorkspaceID: hit.WorkspaceID,
				Title:       page.Title,
				HeadingPath: hit.HeadingPath,
				Snippet:     hit.Snippet,
				Score:       hit.Score,
			})
		}
		return nil
	}

	for _, workspaceID := range workspaceIDs {
		if !wholeWorkspaces[workspaceID] {
			continue
		}
		hits, err := s.pages.SearchChunks(workspaceID, query, rawLimit)
		if err != nil {
			return nil, err
		}
		if err := appendHits(hits, workspaceID, func(*models.Page) bool { return true }); err != nil {
			return nil, err
		}
	}
	for _, workspaceID := range workspaceIDs {
		rootIDs := rootsByWorkspace[workspaceID]
		if len(rootIDs) == 0 {
			continue
		}
		roots, err := s.livePublishedRoots(workspaceID, rootIDs)
		if err != nil {
			return nil, err
		}
		if len(roots) == 0 {
			continue
		}
		hits, err := s.pages.SearchChunks(workspaceID, query, rawLimit)
		if err != nil {
			return nil, err
		}
		if err := appendHits(hits, workspaceID, func(page *models.Page) bool { return pageInAnySubtree(page, roots) }); err != nil {
			return nil, err
		}
	}

	// Rank across workspaces before applying the limit: a later workspace may
	// hold a higher-scoring hit than the first. Ties break on page id so the
	// limited set is stable.
	sort.SliceStable(collected, func(i, j int) bool {
		if collected[i].Score != collected[j].Score {
			return collected[i].Score > collected[j].Score
		}
		return collected[i].PageID < collected[j].PageID
	})
	if len(collected) > limit {
		collected = collected[:limit]
	}
	return collected, nil
}

// PublishedPagesForPortal lists the live pages this portal's knowledge
// base publishes, for the browse listing. Whole-workspace wirings
// contribute every live page of the workspace; subtree wirings contribute
// the root and its descendants. Pages arrive in each workspace's stable
// tree order (wired workspaces in ascending ID order), and a page wired
// through several sources appears once. Mirrors PublishedPageForPortal's
// inclusion rules so browse, search, and detail always agree.
func (s *KnowledgePublicationService) PublishedPagesForPortal(config models.ChannelConfig) ([]models.Page, error) {
	if len(config.KnowledgeBasePageSources) == 0 {
		return nil, nil
	}

	wholeWorkspaces := map[int]bool{}
	rootsByWorkspace := map[int][]int{}
	workspaceIDs := make([]int, 0, len(config.KnowledgeBasePageSources))
	seenWorkspaces := map[int]bool{}
	for _, src := range config.KnowledgeBasePageSources {
		if src.RootPageID == nil {
			wholeWorkspaces[src.WorkspaceID] = true
		}
		if !seenWorkspaces[src.WorkspaceID] {
			seenWorkspaces[src.WorkspaceID] = true
			workspaceIDs = append(workspaceIDs, src.WorkspaceID)
		}
		if src.RootPageID != nil {
			rootsByWorkspace[src.WorkspaceID] = append(rootsByWorkspace[src.WorkspaceID], *src.RootPageID)
		}
	}
	sort.Ints(workspaceIDs)

	out := make([]models.Page, 0, len(config.KnowledgeBasePageSources))
	seenPages := map[int]bool{}
	for _, workspaceID := range workspaceIDs {
		pages, err := s.pages.ListWorkspaceTreeMeta(workspaceID, false)
		if err != nil {
			return nil, err
		}
		roots, err := s.livePublishedRoots(workspaceID, rootsByWorkspace[workspaceID])
		if err != nil {
			return nil, err
		}

		for _, page := range pages {
			if seenPages[page.ID] {
				continue
			}
			included := wholeWorkspaces[workspaceID] || pageInAnySubtree(&page, roots)
			if included {
				seenPages[page.ID] = true
				out = append(out, page)
			}
		}
	}
	return out, nil
}

// PublishedPageForPortal returns the page with the given ID when the
// portal channel publishes it (whole-workspace or subtree wiring) and the
// page is not archived. Any other case is ErrNotFound so callers can emit
// the usual 404 without leaking existence.
func (s *KnowledgePublicationService) PublishedPageForPortal(config models.ChannelConfig, pageID int) (*models.Page, error) {
	page, err := s.pages.GetByID(pageID)
	if err != nil {
		return nil, err
	}
	if page.ArchivedAt != nil {
		return nil, repository.ErrNotFound
	}
	rootIDs := make([]int, 0, len(config.KnowledgeBasePageSources))
	for _, src := range config.KnowledgeBasePageSources {
		if src.WorkspaceID == page.WorkspaceID && src.RootPageID != nil {
			rootIDs = append(rootIDs, *src.RootPageID)
		}
	}
	roots, err := s.livePublishedRoots(page.WorkspaceID, rootIDs)
	if err != nil {
		return nil, err
	}
	rootsByID := make(map[int]*models.Page, len(roots))
	for _, root := range roots {
		rootsByID[root.ID] = root
	}
	for _, src := range config.KnowledgeBasePageSources {
		if src.WorkspaceID != page.WorkspaceID {
			continue
		}
		if src.RootPageID == nil {
			return page, nil
		}
		if pageInRootSubtree(page, rootsByID[*src.RootPageID]) {
			return page, nil
		}
	}
	return nil, repository.ErrNotFound
}

// parseChannelConfig decodes a stored channel config JSON blob.
func parseChannelConfig(configJSON string, out *models.ChannelConfig) error {
	if strings.TrimSpace(configJSON) == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(configJSON), out); err != nil {
		return fmt.Errorf("decode channel config: %w", err)
	}
	return nil
}
