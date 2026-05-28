package validation

type Errors map[string]string

func NewErrors() Errors {
	return make(Errors)
}

func (e Errors) Error() string {
	return "validation failed"
}

func (e Errors) Add(field string, message string) {
	if field != "" && message != "" {
		e[field] = message
	}
}

func (e Errors) HasAny() bool {
	return len(e) > 0
}
