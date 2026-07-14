package repository

import (
	"context"

	"ticket-system/internal/models"
)

func (r *PostgresRepository) GetDashboardSummary() (models.DashboardSummary, error) {

	var summary models.DashboardSummary

	err := r.conn.QueryRow(
		context.Background(),
		`
		SELECT
			COUNT(*) AS total_tickets,

			COUNT(*) FILTER (WHERE status='open') AS open,

			COUNT(*) FILTER (WHERE status='in_progress') AS in_progress,

			COUNT(*) FILTER (WHERE status='closed') AS closed

		FROM tickets
		`,
	).Scan(
		&summary.TotalTickets,
		&summary.Open,
		&summary.InProgress,
		&summary.Closed,
	)

	if err != nil {
		return models.DashboardSummary{}, err
	}

	return summary, nil
}