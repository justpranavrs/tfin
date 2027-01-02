package sharkd

// SetConf sets a preference for the duration of the sharkd session.
func (c *SharkdClient) SetConf(params SetConfParams) (*SetConfResponse, error) {
	response := new(SetConfResponse)
	if err := c.send(MethodSetConf, params, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}

	return response, nil
}

// SetConfParams contains the parameters for a setconf request.
type SetConfParams struct {
	// Name is the preference name.
	Name string `json:"name"`
	// Value is the preference value.
	Value string `json:"value"`
}

// SetConfResult contains the result of a setconf request.
type SetConfResult struct {
	// Status is "OK" on success.
	Status string `json:"status"`
}

// SetConfRequest represents a setconf request sent to sharkd.
type SetConfRequest = Request[SetConfParams]

// SetConfResponse represents a setconf response returned by sharkd.
type SetConfResponse = Response[SetConfResult]
