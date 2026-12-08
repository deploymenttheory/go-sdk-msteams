package audioconferencingprompts

// NewPrompt applies the pinned parameterized constructor's Id validation.
func NewPrompt(id, kind, locale string) (*Prompt, error) {
	if !validID(id) {
		return nil, ErrInput
	}
	return &Prompt{ID: new(id), Type: new(kind), Locale: new(locale)}, nil
}

// NewPromptPackage accepts empty/future default locales and validates its Id.
func NewPromptPackage(id, defaultLocale string) (*PromptPackage, error) {
	if !validID(id) {
		return nil, ErrInput
	}
	value := emptyPackage()
	value.ID, value.DefaultLocale = new(id), new(defaultLocale)
	return &value, nil
}
