package services

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"windshift/internal/models"
	"windshift/internal/repository"
	"windshift/internal/utils"
)

func ValidateHTTPClient(repo *repository.ActionCredentialRepository, config models.HTTPClientConfig, all bool, workspaceIDs []int, owner *int) error {
	if len(config.AllowedURLPatterns) == 0 {
		return errors.New("at least one allowed URL pattern is required")
	}
	for _, pattern := range config.AllowedURLPatterns {
		if strings.TrimSpace(pattern) == "" {
			return errors.New("allowed URL patterns cannot be blank")
		}
	}
	seenHeaders := make(map[string]string, len(config.DefaultHeaders))

	for header := range config.DefaultHeaders {
		if !models.IsValidHTTPHeaderName(header) {
			return fmt.Errorf("invalid HTTP header name %q in default_headers", header)
		}
		normalized := strings.ToLower(strings.TrimSpace(header))
		if previous, exists := seenHeaders[normalized]; exists {
			return fmt.Errorf("headers %q and %q differ only by case or surrounding whitespace", previous, header)
		}
		seenHeaders[normalized] = header
		if models.IsSensitiveHeaderName(header) {
			return fmt.Errorf("header %q is sensitive — use auth/secret_header_refs to reference a credential instead of placing it in default_headers", header)
		}
	}

	if owner != nil {
		if config.TimeoutSecs < 0 || config.TimeoutSecs > 300 {
			return errors.New("HTTP timeout must be between 0 and 300 seconds")
		}
		for _, pattern := range config.AllowedURLPatterns {
			if !validWorkspaceDestination(pattern) {
				return errors.New("workspace clients require a public HTTPS destination with an explicit hostname")
			}
		}
	}
	checkCredScope := func(id int, where string) error {
		cred, err := repo.GetActionCredentialByID(id)
		if err != nil || isManagedCredential(cred) || !cred.IsEnabled || (owner != nil && !workspaceOwnsSecret(cred, *owner)) {
			return fmt.Errorf("%s references an unavailable credential", where)
		}
		if all && !cred.AppliesToAllWorkspaces || !CanCapabilityReference(cred, workspaceIDs) {
			return fmt.Errorf("%s credential does not cover the capability scope", where)
		}
		return nil
	}
	seenSecretHeaders := make(map[string]string, len(config.SecretHeaderRefs)+1)
	if config.Auth != nil {
		if config.Auth.CredentialID <= 0 {
			return errors.New("auth.credential_id is required when auth is set")
		}
		if strings.TrimSpace(config.Auth.HeaderName) == "" {
			return errors.New("auth.header_name is required when auth is set")
		}
		if !models.IsValidHTTPHeaderName(config.Auth.HeaderName) {
			return fmt.Errorf("invalid auth.header_name %q", config.Auth.HeaderName)
		}
		if !models.IsSensitiveHeaderName(config.Auth.HeaderName) {
			return fmt.Errorf("auth.header_name %q is not in the sensitive-header allowlist; rename it to a known auth header (e.g. Authorization, X-API-Key) or use default_headers for non-secret literals", config.Auth.HeaderName)
		}
		normalized := strings.ToLower(strings.TrimSpace(config.Auth.HeaderName))
		seenSecretHeaders[normalized] = config.Auth.HeaderName
		if config.Auth.Placement != "" && config.Auth.Placement != "header" {
			return fmt.Errorf("auth.placement %q is not supported (use \"header\")", config.Auth.Placement)
		}
		if !models.IsValidHTTPAuthScheme(config.Auth.Scheme) {
			return errors.New("auth.scheme must be a single HTTP auth-scheme token without spaces")
		}
		if err := checkCredScope(config.Auth.CredentialID, "auth"); err != nil {
			return err
		}
	}
	for headerName, credentialID := range config.SecretHeaderRefs {
		if strings.TrimSpace(headerName) == "" {
			return errors.New("secret_header_refs contains an empty header name")
		}
		if !models.IsValidHTTPHeaderName(headerName) {
			return fmt.Errorf("invalid secret_header_refs header name %q", headerName)
		}
		if !models.IsSensitiveHeaderName(headerName) {
			return fmt.Errorf("secret_header_refs header %q is not in the sensitive-header allowlist; use default_headers for non-secret literals", headerName)
		}
		normalized := strings.ToLower(strings.TrimSpace(headerName))
		if previous, exists := seenSecretHeaders[normalized]; exists {
			return fmt.Errorf("secret headers %q and %q target the same HTTP header", previous, headerName)
		}
		seenSecretHeaders[normalized] = headerName
		if credentialID <= 0 {
			return fmt.Errorf("secret_header_refs[%q] must reference a credential id > 0", headerName)
		}
		if err := checkCredScope(credentialID, fmt.Sprintf("secret_header_refs[%q]", headerName)); err != nil {
			return err
		}
	}
	return nil
}

func workspaceOwnsSecret(cred *models.ActionCredential, workspaceID int) bool {
	return cred.OwnerWorkspaceID != nil && *cred.OwnerWorkspaceID == workspaceID && !cred.AppliesToAllWorkspaces && len(cred.WorkspaceIDs) == 1 && cred.WorkspaceIDs[0] == workspaceID
}

func validWorkspaceDestination(pattern string) bool {
	u, err := url.Parse(pattern)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || strings.ContainsAny(u.Host, "*%") {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if ip := net.ParseIP(host); ip != nil {
		return utils.IsPublicDestination(ip)
	}
	return strings.Contains(host, ".") && !strings.HasSuffix(host, ".localhost") && !strings.HasSuffix(host, ".local")
}
