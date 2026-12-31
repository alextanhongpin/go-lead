package apiclientmodel

import "time"

type CreateUserRequest struct {
	// Leading and trailing whitespace is trimmed before the length is checked.
	Username string `json:"username"`
	Email    string `json:"email"`
	// Stored as a bcrypt hash and never returned. At most 72 bytes, bcrypt's input
	// limit.
	//
	// Write-only: requests send this value; the API does not return it.
	Password string `json:"password"`
}

type SignupResult struct {
	User  User  `json:"user"`
	Token Token `json:"token"`
}

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Token struct {
	// HS256 JWT. `sub` is the user id; `iss`, `iat`, `nbf` and `exp` are always
	// set. Send it as `Authorization: Bearer <access_token>`.
	AccessToken string `json:"access_token"`
	// Always `Bearer`.
	TokenType string `json:"token_type"`
	// Seconds until the token expires.
	ExpiresIn int64 `json:"expires_in"`
}

type Error struct {
	Code    string         `json:"code"`
	Body    map[string]any `json:"body,omitempty"`
	Query   map[string]any `json:"query,omitempty"`
	Path    map[string]any `json:"path,omitempty"`
	Message string         `json:"message"`
}

type LoginRequest struct {
	// Matched case-insensitively.
	Email string `json:"email"`
	// Write-only: requests send this value; the API does not return it.
	Password string `json:"password"`
}

type LeadList struct {
	Data []Lead `json:"data"`
	// Pass as `cursor` to fetch the next page. Empty when there are no more leads.
	NextCursor string `json:"next_cursor"`
}

type Lead_Source string

type Lead_Status string

// Lead is a person who may become a customer. Visible only to its owner.
type Lead struct {
	ID int64 `json:"id"`
	// The capture form the lead came through. 0 when there is none.
	FormID int64  `json:"form_id"`
	Name   string `json:"name"`
	// Unique per user, ignoring case. May be empty.
	Email   string      `json:"email"`
	Company string      `json:"company"`
	Title   string      `json:"title"`
	Phone   string      `json:"phone"`
	Website string      `json:"website"`
	Source  Lead_Source `json:"source"`
	// What the lead asked for.
	Service string `json:"service"`
	// Where the lead came from in more detail, such as utm_campaign.
	Campaign string      `json:"campaign"`
	Message  string      `json:"message"`
	Status   Lead_Status `json:"status"`
	// Estimated deal value in whole currency units.
	Value int64 `json:"value"`
	// From 0 to 100. Each rule that adds to it is listed in `signals`.
	Score int32 `json:"score"`
	// How the score came about. Only present on a single lead, not in lists.
	Signals []ScoreSignal `json:"signals,omitempty"`
	// Date to get back to the lead, as YYYY-MM-DD, or empty.
	FollowUpOn string `json:"follow_up_on"`
	// When a call, email or meeting was last logged. Absent if never.
	LastContactedAt *time.Time `json:"last_contacted_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type ScoreSignal struct {
	Label  string `json:"label"`
	Points int32  `json:"points"`
	Met    bool   `json:"met"`
}

type CreateLeadRequest_Source string

type CreateLeadRequest_Status string

// CreateLeadRequest is a name or an email is required.
type CreateLeadRequest struct {
	Name *string `json:"name,omitempty"`
	// Unique per user, ignoring case. May be empty.
	Email   *string                   `json:"email,omitempty"`
	Company *string                   `json:"company,omitempty"`
	Title   *string                   `json:"title,omitempty"`
	Phone   *string                   `json:"phone,omitempty"`
	Website *string                   `json:"website,omitempty"`
	Source  *CreateLeadRequest_Source `json:"source,omitempty"`
	// What the lead asked for.
	Service *string `json:"service,omitempty"`
	// Where the lead came from in more detail, such as utm_campaign.
	Campaign *string                   `json:"campaign,omitempty"`
	Message  *string                   `json:"message,omitempty"`
	Status   *CreateLeadRequest_Status `json:"status,omitempty"`
	// Estimated deal value in whole currency units.
	Value *int64 `json:"value,omitempty"`
	// Date to get back to the lead, as YYYY-MM-DD.
	FollowUpOn *string `json:"follow_up_on,omitempty"`
}

type ImportLeadsRequest struct {
	Leads []CreateLeadRequest `json:"leads"`
}

type ImportResult struct {
	Created int64 `json:"created"`
	// Rows skipped because their email is already a lead, or repeats in the
	// import.
	Duplicates int64        `json:"duplicates"`
	Invalid    []InvalidRow `json:"invalid"`
}

type InvalidRow struct {
	// Zero-based index in the request's `leads`.
	Row     int64  `json:"row"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type UpdateLeadRequest_Source string

type UpdateLeadRequest_Status string

// UpdateLeadRequest Only the fields that are present change.
type UpdateLeadRequest struct {
	Name *string `json:"name,omitempty"`
	// Unique per user, ignoring case. May be empty.
	Email   *string                   `json:"email,omitempty"`
	Company *string                   `json:"company,omitempty"`
	Title   *string                   `json:"title,omitempty"`
	Phone   *string                   `json:"phone,omitempty"`
	Website *string                   `json:"website,omitempty"`
	Source  *UpdateLeadRequest_Source `json:"source,omitempty"`
	// What the lead asked for.
	Service *string `json:"service,omitempty"`
	// Where the lead came from in more detail, such as utm_campaign.
	Campaign *string                   `json:"campaign,omitempty"`
	Message  *string                   `json:"message,omitempty"`
	Status   *UpdateLeadRequest_Status `json:"status,omitempty"`
	// Estimated deal value in whole currency units.
	Value *int64 `json:"value,omitempty"`
	// Date to get back to the lead, as YYYY-MM-DD. An empty string clears it.
	FollowUpOn *string `json:"follow_up_on,omitempty"`
}

type LeadEventList struct {
	Data []LeadEvent `json:"data"`
	// Pass as `cursor` to fetch the next page. Empty when there are no more
	// events.
	NextCursor string `json:"next_cursor"`
}

type LeadEvent_Kind string

// LeadEvent One entry of a lead's timeline.
type LeadEvent struct {
	ID        int64          `json:"id"`
	Kind      LeadEvent_Kind `json:"kind"`
	Body      string         `json:"body"`
	CreatedAt time.Time      `json:"created_at"`
}

type CreateLeadEventRequest_Kind string

type CreateLeadEventRequest struct {
	Kind CreateLeadEventRequest_Kind `json:"kind"`
	// Required for a note.
	Body *string `json:"body,omitempty"`
}

type LeadStats struct {
	// Every pipeline stage, in order.
	Statuses []LeadStatusCount `json:"statuses"`
	// Sources that have leads, largest first.
	Sources []LeadSourceCount `json:"sources"`
	// New leads on each of the last 30 calendar days, oldest first.
	Days []LeadDayCount `json:"days"`
	// Open leads whose follow-up date is today or earlier.
	Due int64 `json:"due"`
	// The part of `due` that is before today.
	Overdue int64 `json:"overdue"`
}

type LeadStatusCount_Status string

type LeadStatusCount struct {
	Status LeadStatusCount_Status `json:"status"`
	Leads  int64                  `json:"leads"`
	Value  int64                  `json:"value"`
}

type LeadSourceCount_Source string

type LeadSourceCount struct {
	Source LeadSourceCount_Source `json:"source"`
	Leads  int64                  `json:"leads"`
	Won    int64                  `json:"won"`
}

type LeadDayCount struct {
	// YYYY-MM-DD.
	Day   string `json:"day"`
	Leads int64  `json:"leads"`
}

type FormList struct {
	Data []Form `json:"data"`
	// Pass as `cursor` to fetch the next page. Empty when there are no more forms.
	NextCursor string `json:"next_cursor"`
}

// Form is a public capture form. Its page is /f/{slug}.
type Form struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	// Internal name; visitors do not see it.
	Name     string `json:"name"`
	Headline string `json:"headline"`
	Intro    string `json:"intro"`
	// Defaults to "Send" when empty.
	ButtonLabel string `json:"button_label"`
	// Shown after submitting. A default is used when empty.
	Thanks     string `json:"thanks"`
	AskCompany bool   `json:"ask_company"`
	AskTitle   bool   `json:"ask_title"`
	AskPhone   bool   `json:"ask_phone"`
	AskMessage bool   `json:"ask_message"`
	// An inactive form is 404 for visitors.
	Active      bool      `json:"active"`
	Views       int64     `json:"views"`
	Submissions int64     `json:"submissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// What a visitor must choose one from. Empty when the form does not ask.
	Services []string `json:"services"`
}

// SaveFormRequest is the full content of the form. Name and email are always
// asked.
type SaveFormRequest struct {
	// Internal name; visitors do not see it.
	Name     string  `json:"name"`
	Headline string  `json:"headline"`
	Intro    *string `json:"intro,omitempty"`
	// Defaults to "Send" when empty.
	ButtonLabel *string `json:"button_label,omitempty"`
	// Shown after submitting. A default is used when empty.
	Thanks     *string `json:"thanks,omitempty"`
	AskCompany bool    `json:"ask_company"`
	AskTitle   bool    `json:"ask_title"`
	AskPhone   bool    `json:"ask_phone"`
	AskMessage bool    `json:"ask_message"`
	// An inactive form is 404 for visitors.
	Active bool `json:"active"`
	// What a visitor must choose one from. Leave it out for a form that does not
	// ask. Blanks and repeats are dropped.
	Services []string `json:"services,omitempty"`
}

// PublicForm What a visitor needs to render a form.
type PublicForm struct {
	Headline    string `json:"headline"`
	Intro       string `json:"intro"`
	ButtonLabel string `json:"button_label"`
	Thanks      string `json:"thanks"`
	AskCompany  bool   `json:"ask_company"`
	AskTitle    bool   `json:"ask_title"`
	AskPhone    bool   `json:"ask_phone"`
	AskMessage  bool   `json:"ask_message"`
	// What the visitor must choose one from. Empty when the form does not ask.
	Services []string `json:"services"`
}

// SubmitFormRequest Fields that the form does not ask for are ignored.
type SubmitFormRequest struct {
	Name    *string `json:"name,omitempty"`
	Email   string  `json:"email"`
	Company *string `json:"company,omitempty"`
	Title   *string `json:"title,omitempty"`
	Phone   *string `json:"phone,omitempty"`
	Message *string `json:"message,omitempty"`
	// One of the form's services, spelled the same. Required if the form has any.
	Service  *string `json:"service,omitempty"`
	Campaign *string `json:"campaign,omitempty"`
	// A trap for bots. People never see it; a submission that fills it in is
	// dropped.
	Fax *string `json:"fax,omitempty"`
}
