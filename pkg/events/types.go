package events

import (
    "crypto/rand"
    "encoding/hex"
    "strings"
    "time"
)

// Event represents a cross-MS event envelope.
type Event struct {
    ID        string                 `json:"id"`
    Type      string                 `json:"type"`
    Source    string                 `json:"source"`
    Version   int                    `json:"version"`
    Timestamp time.Time              `json:"timestamp"`
    Data      map[string]interface{} `json:"data,omitempty"`
    Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// NewEvent creates a basic event instance.
func NewEvent(eventType, source string, data map[string]interface{}) *Event {
    if data == nil {
        data = map[string]interface{}{}
    }
    return &Event{
        ID:        GenerateEventID(),
        Type:      eventType,
        Source:    source,
        Version:   1,
        Timestamp: time.Now(),
        Data:      data,
        Metadata:  map[string]interface{}{},
    }
}

// GenerateEventID returns a random hex id.
func GenerateEventID() string {
    b := make([]byte, 16)
    _, _ = rand.Read(b)
    return hex.EncodeToString(b)
}

// IsValidEventType ensures the type follows "namespace.action" style.
func IsValidEventType(t string) bool {
    return strings.Count(t, ".") >= 1 && len(t) <= 128
}

// IsValidSource ensures non-empty and bounded.
func IsValidSource(s string) bool {
    return s != "" && len(s) <= 64
}

// Common event type constants (non-exhaustive; extend per MS needs without breaking existing).
const (
    // User
    EventTypeUserCreated   = "user.created"
    EventTypeUserUpdated   = "user.updated"
    EventTypeUserDeleted   = "user.deleted"
    EventTypeUserVerified  = "user.verified"
    EventTypeUserBanned    = "user.banned"
    EventTypeUserUnbanned  = "user.unbanned"
    EventTypeUserFollowed  = "user.followed"
    EventTypeUserUnfollowed = "user.unfollowed"

    // Booking
    EventTypeBookingCreated   = "booking.created"
    EventTypeBookingConfirmed = "booking.confirmed"
    EventTypeBookingCancelled = "booking.cancelled"
    EventTypeBookingCompleted = "booking.completed"
    EventTypeBookingCheckIn   = "booking.checkin"
    EventTypeBookingCheckOut  = "booking.checkout"
    EventTypeBookingRated     = "booking.rated"

    // Venue/Ground/Slot
    EventTypeVenueCreated  = "venue.created"
    EventTypeVenueUpdated  = "venue.updated"
    EventTypeVenueDeleted  = "venue.deleted"
    EventTypeVenueVerified = "venue.verified"
    EventTypeGroundCreated = "ground.created"
    EventTypeGroundUpdated = "ground.updated"
    EventTypeGroundDeleted = "ground.deleted"
    EventTypeSlotCreated   = "slot.created"
    EventTypeSlotUpdated   = "slot.updated"
    EventTypeSlotReserved  = "slot.reserved"
    EventTypeSlotReleased  = "slot.released"

    // Team
    EventTypeTeamCreated            = "team.created"
    EventTypeTeamUpdated            = "team.updated"
    EventTypeTeamDeleted            = "team.deleted"
    EventTypeTeamMemberAdded        = "team.member_added"
    EventTypeTeamMemberRemoved      = "team.member_removed"
    EventTypeTeamInvited            = "team.invited"
    EventTypeTeamChallengeCreated   = "team.challenge_created"
    EventTypeTeamChallengeAccepted  = "team.challenge_accepted"
    EventTypeTeamChallengeRejected  = "team.challenge_rejected"

    // Payment
    EventTypePaymentInitiated = "payment.initiated"
    EventTypePaymentCompleted = "payment.completed"
    EventTypePaymentFailed    = "payment.failed"
    EventTypePaymentRefunded  = "payment.refunded"

    // Notification
    EventTypeNotificationSent      = "notification.sent"
    EventTypeNotificationDelivered = "notification.delivered"
    EventTypeNotificationFailed    = "notification.failed"
    EventTypeNotificationRead      = "notification.read"

    // System
    EventTypeSystemMaintenance = "system.maintenance"
    EventTypeSystemAlert       = "system.alert"
    EventTypeSystemError       = "system.error"
)

// Common sources identifiers for microservices (informational only).
const (
    SourceUserMS         = "user-ms"
    SourceBookingMS      = "booking-ms"
    SourceSportMS        = "sport-ms"
    SourceNotificationMS = "notification-ms"
    SourceAdminMS        = "admin"
)

