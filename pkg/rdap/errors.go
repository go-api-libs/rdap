package rdap

// Error formats as e.g. "rdap: No RDAP service is available for this resource".
func (e *Error) Error() string {
	if e.Title == "" {
		return "rdap: the registry gave no reason"
	}

	return "rdap: " + e.Title
}
