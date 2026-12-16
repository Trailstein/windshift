package database

import (
	"encoding/json"
	"fmt"
)

const webhookCollectionCandidates = `FROM channels WHERE type = 'webhook' AND direction = 'outbound'
	AND (config LIKE '%"collections"%' OR config LIKE '%"webhook_collection_ids"%')`

const webhookCollectionScopeCheck = `SELECT CASE WHEN EXISTS (SELECT 1 ` + webhookCollectionCandidates + `) THEN 0 ELSE 1 END`

// removeWebhookCollectionScope keeps previously non-matching hooks restricted to no workspaces.
func removeWebhookCollectionScope(db Database) error {
	return WithTx(db, func(tx Tx) error {
		rows, err := tx.Query(`SELECT id, config ` + webhookCollectionCandidates)
		if err != nil {
			return err
		}
		defer rows.Close()
		updates := make(map[int]string)
		for rows.Next() {
			var id int
			var raw []byte
			if err := rows.Scan(&id, &raw); err != nil {
				return err
			}
			var config map[string]json.RawMessage
			if err := json.Unmarshal(raw, &config); err != nil {
				continue
			}
			var scope string
			if value, ok := config["webhook_scope_type"]; ok {
				if err := json.Unmarshal(value, &scope); err != nil {
					continue
				}
			}
			if scope == "collections" {
				config["webhook_scope_type"] = json.RawMessage(`"workspaces"`)
				config["webhook_workspace_ids"] = json.RawMessage(`[]`)
			} else if _, found := config["webhook_collection_ids"]; !found {
				continue
			}
			delete(config, "webhook_collection_ids")
			updated, err := json.Marshal(config)
			if err != nil {
				return fmt.Errorf("encode webhook %d: %w", id, err)
			}
			updates[id] = string(updated)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for id, config := range updates {
			if _, err := tx.Exec(`UPDATE channels SET config = ? WHERE id = ?`, config, id); err != nil {
				return fmt.Errorf("update webhook %d: %w", id, err)
			}
		}
		return nil
	})
}
