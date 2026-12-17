package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"windshift/internal/database"
	"windshift/internal/models"
)

type LeaveRepository struct {
	db database.Database
}

func NewLeaveRepository(db database.Database) *LeaveRepository {
	return &LeaveRepository{db: db}
}

// activeLeaveDateWhere returns a dialect-appropriate WHERE fragment matching
// rows where today falls between the given start/end columns. SQLite stores
// timestamps as full RFC3339 strings via the time.Time driver mapping, so the
// raw value can be `2026-05-12T22:00:00+02:00` even on a `DATE` column —
// comparing that lexicographically to CURRENT_DATE (a bare YYYY-MM-DD) is
// wrong because the longer string sorts as greater. The substring extracts
// just the date portion. Postgres stores native DATE values, so the bare
// comparison is correct there. Driver branching matches the convention in
// item_list.go.
func activeLeaveDateWhere(driver, startCol, endCol string) string {
	return leaveDateWhere(driver, startCol, endCol, "CURRENT_DATE")
}

func leaveDateWhere(driver, startCol, endCol, day string) string {
	if driver != "postgres" {
		startCol = fmt.Sprintf("substr(%s, 1, 10)", startCol)
		endCol = fmt.Sprintf("substr(%s, 1, 10)", endCol)
	}
	return fmt.Sprintf("%s <= %s AND %s >= %s", startCol, day, endCol, day)
}

// OnCallLeave maps absent responders to available team substitutes on the
// schedule's local date. The latest starting period wins for overlapping
// leave. A nil value means there is no eligible substitute.
func (r *LeaveRepository) OnCallLeave(teamID int, day string, userIDs []int) (map[int]*models.OnCallUserEntry, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	ids, args := inPlaceholders(userIDs)
	dateWhere := leaveDateWhere(r.db.GetDriverName(), "start_date", "end_date", "?")
	rows, err := r.db.Query(fmt.Sprintf(`
		WITH active_leave AS NOT MATERIALIZED (
			SELECT id, user_id, substitute_user_id, start_date
			FROM user_leave_periods WHERE is_active = true AND %s
		)
		SELECT lp.user_id, sub.id, sub.first_name || ' ' || sub.last_name, sub.email
		FROM active_leave lp
		LEFT JOIN users sub ON sub.id = lp.substitute_user_id AND sub.is_active = true
			AND sub.id IN (
				SELECT user_id FROM team_members WHERE team_id = ?
				UNION ALL
				SELECT gm.user_id FROM team_groups tg
				JOIN group_members gm ON gm.group_id = tg.group_id WHERE tg.team_id = ?
			)
			AND NOT EXISTS (SELECT 1 FROM active_leave away WHERE away.user_id = sub.id)
		WHERE lp.user_id IN (%s)
		ORDER BY lp.start_date DESC, lp.id DESC
	`, dateWhere, ids), append([]any{day, day, teamID, teamID}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("get on-call leave: %w", err)
	}
	defer func() { _ = rows.Close() }()

	leave := make(map[int]*models.OnCallUserEntry)
	for rows.Next() {
		var userID int
		var substituteID sql.NullInt64
		var name, email sql.NullString
		if err := rows.Scan(&userID, &substituteID, &name, &email); err != nil {
			return nil, err
		}
		if _, exists := leave[userID]; exists {
			continue
		}
		if !substituteID.Valid {
			leave[userID] = nil
			continue
		}
		leave[userID] = &models.OnCallUserEntry{
			UserID: int(substituteID.Int64), UserName: name.String, UserEmail: email.String,
		}
	}
	return leave, rows.Err()
}

func (r *LeaveRepository) GetByID(id int) (*models.UserLeavePeriod, error) {
	var leave models.UserLeavePeriod
	var substituteID sql.NullInt64
	var substituteName sql.NullString
	var userName sql.NullString

	err := r.db.QueryRow(`
		SELECT lp.id, lp.user_id, lp.substitute_user_id, lp.start_date, lp.end_date,
			lp.reason, lp.is_active, lp.created_at, lp.updated_at,
			sub.first_name || ' ' || sub.last_name as substitute_name,
			u.first_name || ' ' || u.last_name as user_name
		FROM user_leave_periods lp
		LEFT JOIN users sub ON sub.id = lp.substitute_user_id
		LEFT JOIN users u ON u.id = lp.user_id
		WHERE lp.id = ?
	`, id).Scan(
		&leave.ID, &leave.UserID, &substituteID, &leave.StartDate, &leave.EndDate,
		&leave.Reason, &leave.IsActive, &leave.CreatedAt, &leave.UpdatedAt,
		&substituteName, &userName,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if substituteID.Valid {
		id := int(substituteID.Int64)
		leave.SubstituteUserID = &id
	}
	leave.SubstituteName = substituteName.String
	leave.UserName = userName.String

	return &leave, nil
}

func (r *LeaveRepository) GetForUser(userID int) ([]models.UserLeavePeriod, error) {
	rows, err := r.db.Query(`
		SELECT lp.id, lp.user_id, lp.substitute_user_id, lp.start_date, lp.end_date,
			lp.reason, lp.is_active, lp.created_at, lp.updated_at,
			sub.first_name || ' ' || sub.last_name as substitute_name
		FROM user_leave_periods lp
		LEFT JOIN users sub ON sub.id = lp.substitute_user_id
		WHERE lp.user_id = ?
		ORDER BY lp.start_date DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var periods []models.UserLeavePeriod
	for rows.Next() {
		var lp models.UserLeavePeriod
		var substituteID sql.NullInt64
		var substituteName sql.NullString

		err := rows.Scan(
			&lp.ID, &lp.UserID, &substituteID, &lp.StartDate, &lp.EndDate,
			&lp.Reason, &lp.IsActive, &lp.CreatedAt, &lp.UpdatedAt,
			&substituteName,
		)
		if err != nil {
			return nil, err
		}

		if substituteID.Valid {
			id := int(substituteID.Int64)
			lp.SubstituteUserID = &id
		}
		lp.SubstituteName = substituteName.String
		periods = append(periods, lp)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return periods, nil
}

func (r *LeaveRepository) GetActiveForUserInTx(ctx context.Context, tx database.Tx, userID int) (*models.UserLeavePeriod, error) {
	var leave models.UserLeavePeriod
	var substituteID sql.NullInt64
	var substituteName sql.NullString

	dateWhere := activeLeaveDateWhere(r.db.GetDriverName(), "lp.start_date", "lp.end_date")
	err := tx.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT lp.id, lp.user_id, lp.substitute_user_id, lp.start_date, lp.end_date,
			lp.reason, lp.is_active, lp.created_at, lp.updated_at,
			sub.first_name || ' ' || sub.last_name as substitute_name
		FROM user_leave_periods lp
		LEFT JOIN users sub ON sub.id = lp.substitute_user_id
		WHERE lp.user_id = ? AND lp.is_active = true
			AND %s
		LIMIT 1
	`, dateWhere), userID).Scan(
		&leave.ID, &leave.UserID, &substituteID, &leave.StartDate, &leave.EndDate,
		&leave.Reason, &leave.IsActive, &leave.CreatedAt, &leave.UpdatedAt,
		&substituteName,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // No active leave is normal
	}
	if err != nil {
		return nil, err
	}

	if substituteID.Valid {
		id := int(substituteID.Int64)
		leave.SubstituteUserID = &id
	}
	leave.SubstituteName = substituteName.String

	return &leave, nil
}

// IsUserOnLeave checks if user is currently on leave, returns substitute ID if set
func (r *LeaveRepository) IsUserOnLeave(userID int) (isOnLeave bool, substitutePtr *int, retErr error) {
	var substituteID sql.NullInt64
	dateWhere := activeLeaveDateWhere(r.db.GetDriverName(), "start_date", "end_date")
	err := r.db.QueryRow(fmt.Sprintf(`
		SELECT substitute_user_id
		FROM user_leave_periods
		WHERE user_id = ? AND is_active = true
			AND %s
		LIMIT 1
	`, dateWhere), userID).Scan(&substituteID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}

	if substituteID.Valid {
		id := int(substituteID.Int64)
		return true, &id, nil
	}
	return true, nil, nil
}

func (r *LeaveRepository) Create(userID int, substituteUserID *int, startDate, endDate, reason string) (int, error) {
	now := time.Now()
	var id int64
	err := r.db.QueryRowWrite(`
		INSERT INTO user_leave_periods (user_id, substitute_user_id, start_date, end_date, reason, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, true, ?, ?) RETURNING id
	`, userID, substituteUserID, startDate, endDate, reason, now, now).Scan(&id)
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (r *LeaveRepository) Update(id int, substituteUserID *int, startDate, endDate, reason string) error {
	now := time.Now()
	_, err := r.db.ExecWrite(`
		UPDATE user_leave_periods
		SET substitute_user_id = ?, start_date = ?, end_date = ?, reason = ?, updated_at = ?
		WHERE id = ?
	`, substituteUserID, startDate, endDate, reason, now, id)
	return err
}

func (r *LeaveRepository) Delete(id int) error {
	_, err := r.db.ExecWrite("DELETE FROM user_leave_periods WHERE id = ?", id)
	return err
}
