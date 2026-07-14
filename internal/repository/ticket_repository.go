package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"ticket-system/internal/models"
)

func (r *PostgresRepository) CreateTicket(userID int, title, description string) (models.Ticket, error) {

	var ticket models.Ticket

	err := r.conn.QueryRow(
		context.Background(),
		`
		INSERT INTO tickets(title, description, status, user_id)
		VALUES($1,$2,$3,$4)
		RETURNING
		    id,
		    title,
		    description,
		    status,
		    user_id,
		    created_at,
		    updated_at
		`,
		title,
		description,
		models.StatusOpen,
		userID,
	).Scan(
		&ticket.ID,
		&ticket.Title,
		&ticket.Description,
		&ticket.Status,
		&ticket.UserID,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
	)

	if err != nil {
		return models.Ticket{}, err
	}

	return ticket, nil
}

func (r *PostgresRepository) ListTicketsByUser(userID int) ([]models.Ticket, error) {

	rows, err := r.conn.Query(
		context.Background(),
		`
		SELECT
		    id,
		    title,
		    description,
		    status,
		    user_id,
		    created_at,
		    updated_at
		FROM tickets
		WHERE user_id=$1
		ORDER BY id
		`,
		userID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var tickets []models.Ticket

	for rows.Next() {

		var ticket models.Ticket

		err := rows.Scan(
			&ticket.ID,
			&ticket.Title,
			&ticket.Description,
			&ticket.Status,
			&ticket.UserID,
			&ticket.CreatedAt,
			&ticket.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		tickets = append(tickets, ticket)
	}

	return tickets, nil
}

func (r *PostgresRepository) GetTicket(id int) (models.Ticket, error) {

	var ticket models.Ticket

	err := r.conn.QueryRow(
		context.Background(),
		`
		SELECT
		    id,
		    title,
		    description,
		    status,
		    user_id,
		    created_at,
		    updated_at
		FROM tickets
		WHERE id=$1
		`,
		id,
	).Scan(
		&ticket.ID,
		&ticket.Title,
		&ticket.Description,
		&ticket.Status,
		&ticket.UserID,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.Ticket{}, ErrTicketNotFound
	}

	if err != nil {
		return models.Ticket{}, err
	}

	return ticket, nil
}

func (r *PostgresRepository) UpdateTicketStatus(id, userID int, newStatus models.Status) (models.Ticket, error) {

	ticket, err := r.GetTicket(id)
	if err != nil {
		return models.Ticket{}, err
	}

	if ticket.UserID != userID {
		return models.Ticket{}, ErrTicketNotFound
	}

	if !models.CanTransition(ticket.Status, newStatus) {
		return models.Ticket{}, ErrInvalidTransition
	}

	_, err = r.conn.Exec(
		context.Background(),
		`
		UPDATE tickets
		SET status=$1,
		    updated_at=NOW()
		WHERE id=$2
		`,
		newStatus,
		id,
	)

	if err != nil {
		return models.Ticket{}, err
	}

	return r.GetTicket(id)
}