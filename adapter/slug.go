package adapter

import "crypto/rand"

// SlugGenerator makes public form identifiers.
type SlugGenerator struct{}

// NewSlug returns 26 random base32 characters (130 bits), so a form's link
// cannot be guessed.
func (SlugGenerator) NewSlug() string { return rand.Text() }
