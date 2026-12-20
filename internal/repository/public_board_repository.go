package repository

import (
	"context"
	"database/sql"

	"windshift/internal/database"
	"windshift/internal/models"
)

type PublicBoardRepository struct {
	db database.Database
}

func NewPublicBoardRepository(db database.Database) *PublicBoardRepository {
	return &PublicBoardRepository{db: db}
}

type PublicBoardSource struct {
	ID                                  int
	WorkspaceID                         *int
	Name, Description, Query, UpdatedAt string
	Swimlanes                           bool
}

// Source resolves a public slug or an already authorized portal placement.
func (r *PublicBoardRepository) Source(ctx context.Context, slug string, portalCollectionID *int) (*PublicBoardSource, error) {
	where, value := `public_slug = ? AND is_public = true`, any(slug)
	if portalCollectionID != nil {
		where, value = `id = ? AND board_enabled = true`, *portalCollectionID
	}
	var source PublicBoardSource
	err := r.db.QueryRowReadContext(ctx, `
		SELECT id, workspace_id, name, COALESCE(description, ''), COALESCE(ql_query, ''),
		       public_milestone_swimlanes, updated_at
		FROM collections WHERE is_private = false AND public_revoked_at IS NULL AND `+where, value).
		Scan(&source.ID, &source.WorkspaceID, &source.Name, &source.Description, &source.Query, &source.Swimlanes, &source.UpdatedAt)
	if err != nil {
		return nil, notFoundOrWrap(err, "resolve board publication")
	}
	return &source, nil
}

func (r *PublicBoardRepository) DefaultColumns(ctx context.Context) ([]models.BoardColumn, error) {
	rows, err := r.db.QueryReadContext(ctx, `
		SELECT c.id, c.name, c.color, s.id
		FROM status_categories c LEFT JOIN statuses s ON s.category_id = c.id
		ORDER BY c.is_completed, c.id, s.id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var columns []models.BoardColumn
	for rows.Next() {
		var col models.BoardColumn
		var statusID sql.NullInt64
		if err := rows.Scan(&col.ID, &col.Name, &col.Color, &statusID); err != nil {
			return nil, err
		}
		if len(columns) == 0 || columns[len(columns)-1].ID != col.ID {
			columns = append(columns, col)
		}
		if statusID.Valid {
			last := &columns[len(columns)-1]
			last.StatusIDs = append(last.StatusIDs, int(statusID.Int64))
		}
	}
	return columns, rows.Err()
}

func (r *PublicBoardRepository) Comments(ctx context.Context, itemID int) ([]models.PublicBoardComment, error) {
	rows, err := r.db.QueryReadContext(ctx, `
		SELECT COALESCE(u.first_name || ' ' || u.last_name, pc.name, 'Unknown'),
		       COALESCE(u.avatar_url, ''), c.content, c.created_at
		FROM comments c
		LEFT JOIN users u ON c.author_id = u.id
		LEFT JOIN portal_customers pc ON c.portal_customer_id = pc.id
		WHERE c.item_id = ? AND c.is_private = false
		ORDER BY c.created_at ASC`, itemID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	comments := []models.PublicBoardComment{}
	for rows.Next() {
		var c models.PublicBoardComment
		if err := rows.Scan(&c.AuthorName, &c.AuthorAvatar, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

type PublicBoardAttachment struct {
	ItemID           int
	FilePath         string
	MimeType         string
	OriginalFilename string
}

func (r *PublicBoardRepository) Attachment(ctx context.Context, id int) (*PublicBoardAttachment, error) {
	var a PublicBoardAttachment
	err := r.db.QueryRowReadContext(ctx, `
		SELECT item_id, file_path, mime_type, original_filename
		FROM attachments WHERE id = ? AND is_internal = false AND item_id IS NOT NULL
		  AND (entity_type IS NULL OR entity_type = '' OR entity_type = 'item')`, id).
		Scan(&a.ItemID, &a.FilePath, &a.MimeType, &a.OriginalFilename)
	if err != nil {
		return nil, notFoundOrWrap(err, "get public board attachment")
	}
	return &a, nil
}
