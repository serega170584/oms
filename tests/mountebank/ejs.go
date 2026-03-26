package mountebank

import (
	"errors"
	"os"
	"path/filepath"

	json "github.com/json-iterator/go"
)

// EJSReader is struct to reading ejs files
// Full contract: http://www.mbtest.org/docs/api/contracts
type EJSReader struct {
	filepath string
}

// EJS is struct of configuration of mbtest mock server
// Full contract: http://www.mbtest.org/docs/api/contracts
type EJS struct {
	Port           int    `json:"port"`
	Protocol       string `json:"protocol"`
	Services       any    `json:"services,omitempty"`
	Options        any    `json:"options,omitempty"`
	LogLevel       string `json:"loglevel,omitempty"`
	RecordRequests bool   `json:"recordRequests,omitempty"`
	Stubs          []struct {
		Responses  []map[string]any `json:"responses"`
		Predicates []map[string]any `json:"predicates"`
	} `json:"stubs"`
}

// NewEJSReader is constructor of EJSReader.
func NewEJSReader(path, filename string) (*EJSReader, error) {
	_, err := os.Stat(filepath.Join(path, filename))
	if errors.Is(err, os.ErrNotExist) {
		return nil, err //nolint:wrapcheck
	}

	return &EJSReader{
		filepath: filepath.Join(path, filename),
	}, nil
}

// Read method is read of ejs file
//
//nolint:wrapcheck
func (r *EJSReader) Read() (*EJS, error) {
	bytes, err := os.ReadFile(r.filepath)
	if err != nil {
		return nil, err
	}
	ejs := NewEJS()
	err = ejs.Unmarshall(bytes)
	if err != nil {
		return nil, err
	}

	return ejs, nil
}

// NewEJS is constructor of EJS struct of mountebank mockserver
// Full contract: http://www.mbtest.org/docs/api/contracts
func NewEJS() *EJS {
	return &EJS{}
}

// Marshall transform struct to bytes.
func (e *EJS) Marshall() ([]byte, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}

	return b, nil
}

// Unmarshall transform bytes to struct.
func (e *EJS) Unmarshall(bytes []byte) error {
	err := json.Unmarshal(bytes, e)
	if err != nil {
		return err //nolint:wrapcheck
	}

	return nil
}
