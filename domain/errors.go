package domain

import (
	"github.com/alextanhongpin/errors/cause"
	"github.com/alextanhongpin/errors/codes"
)

var (
	// User domain errors
	ErrUserNotFound    = cause.New(codes.NotFound, "user/not_found", "User not found")
	ErrUserExists      = cause.New(codes.Exists, "user/exists", "Username or email is already taken")
	ErrInvalidUsername = cause.New(codes.BadRequest, "user/invalid_username", "Username is required and must be at most 32 characters")
	ErrInvalidEmail    = cause.New(codes.BadRequest, "user/invalid_email", "Email is invalid")
	ErrInvalidPassword = cause.New(codes.BadRequest, "user/invalid_password", "Password must be between 8 and 72 bytes")

	// Lead domain errors
	// ErrLeadNotFound is returned for a missing lead and equally for one that
	// belongs to someone else. It maps to 404, never 403.
	ErrLeadNotFound         = cause.New(codes.NotFound, "lead/not_found", "Lead not found")
	ErrLeadExists           = cause.New(codes.Exists, "lead/exists", "You already have a lead with this email")
	ErrInvalidLeadName      = cause.New(codes.BadRequest, "lead/invalid_name", "A name or an email is required, and the name must be at most 200 characters")
	ErrInvalidLeadEmail     = cause.New(codes.BadRequest, "lead/invalid_email", "Email is invalid")
	ErrInvalidLeadService   = cause.New(codes.BadRequest, "lead/invalid_service", "Choose one of the listed services")
	ErrInvalidLeadText      = cause.New(codes.BadRequest, "lead/invalid_text", "One of the fields is too long")
	ErrInvalidLeadStatus    = cause.New(codes.BadRequest, "lead/invalid_status", "Status must be new, contacted, qualified, proposal, won or lost")
	ErrInvalidLeadSource    = cause.New(codes.BadRequest, "lead/invalid_source", "Source must be form, import, referral, event, outbound or other")
	ErrInvalidLeadValue     = cause.New(codes.BadRequest, "lead/invalid_value", "Value must be between 0 and 1000000000000")
	ErrInvalidLeadSort      = cause.New(codes.BadRequest, "lead/invalid_sort", "Sort must be recent, score or due")
	ErrInvalidLeadEventKind = cause.New(codes.BadRequest, "lead/invalid_event_kind", "Kind must be note, call, email or meeting")
	ErrInvalidLeadEventBody = cause.New(codes.BadRequest, "lead/invalid_event_body", "Body must be at most 5000 characters, and a note cannot be empty")
	ErrInvalidLeadImport    = cause.New(codes.BadRequest, "lead/invalid_import", "An import must have between 1 and 1000 rows")
	ErrInvalidTimezone      = cause.New(codes.BadRequest, "lead/invalid_timezone", "Timezone must be an IANA name such as Asia/Singapore")

	// Form domain errors
	// ErrFormNotFound also covers another user's form and, for the public, an
	// inactive one.
	ErrFormNotFound        = cause.New(codes.NotFound, "form/not_found", "Form not found")
	ErrInvalidFormName     = cause.New(codes.BadRequest, "form/invalid_name", "Name is required and must be at most 100 characters")
	ErrInvalidFormServices = cause.New(codes.BadRequest, "form/invalid_services", "A form can offer at most 20 services, each at most 100 characters")
	ErrInvalidFormText     = cause.New(codes.BadRequest, "form/invalid_text", "Headline is required, and one of the texts may be too long")

	// Auth domain errors
	// ErrInvalidCredentials is returned for every login failure, so a caller
	// cannot tell an unknown email from a wrong password.
	ErrInvalidCredentials = cause.New(codes.Unauthorized, "auth/invalid_credentials", "Email or password is incorrect")
	// ErrInvalidToken is returned when a token is well-formed and signed but
	// no longer usable, for example because its user was deleted.
	ErrInvalidToken = cause.New(codes.Unauthorized, "auth/invalid_token", "Token is invalid")
)
