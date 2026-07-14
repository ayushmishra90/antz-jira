package repository

import (
	"time"

	"ticket-system/internal/models"
)

type Repository interface {

	// User
	CreateUser(email, passwordHash string) (models.User, error)
	GetUserByEmail(email string) (models.User, error)

	// Refresh Token
	SaveRefreshToken(userID int, token string, expiry time.Time) error
	GetRefresh(token string) (models.RefreshToken, error)
	DeleteRefreshToken(token string) error

	// Ticket
	CreateTicket(userID int, title, description string) (models.Ticket, error)
	ListTicketsByUser(userID int) ([]models.Ticket, error)
	GetTicket(id int) (models.Ticket, error)
	UpdateTicketStatus(id, userID int, status models.Status) (models.Ticket, error)

	// Dashboard
	GetDashboardSummary() (models.DashboardSummary, error)
}