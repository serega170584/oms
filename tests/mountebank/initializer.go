package mountebank

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Scheme string `envconfig:"PROJECT_MB_SCHEME" default:"http"`
	Host   string `envconfig:"PROJECT_MB_HOST" default:"127.0.0.1"`
	Port   int    `envconfig:"PROJECT_MB_PORT" default:"8081"`
}

type Initializer struct {
	namespace string
	testName  string
	client    *ConfigureClient
}

func getParamsTest(cfg *Config) []Params {
	return []Params{
		WithHost(cfg.Host),
		WithMbPort(cfg.Port),
		WithScheme(cfg.Scheme),
	}
}

func getEJS(namespace, testName string) (*EJS, error) {
	fileName := fmt.Sprintf("%s.ejs", testName)

	_, f, _, _ := runtime.Caller(0)
	dir := path.Join(path.Dir(f))
	root := filepath.Dir(dir)

	absPath, _ := filepath.Abs(filepath.Join(root, "mountebank", "ejs"))
	p := filepath.Join(absPath, namespace)

	reader, err := NewEJSReader(p, fileName)

	if err != nil {
		return nil, err
	}
	ejs, err := reader.Read()

	if err != nil {
		return nil, err
	}

	return ejs, nil
}

func provideConfigFromEnv() (*Config, error) {
	cfg := new(Config)

	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read .env file %w", err)
	}

	err := envconfig.Process("", cfg)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}

	return cfg, nil
}

func getConfigureClient() (*ConfigureClient, error) {
	cfg, err := provideConfigFromEnv()
	if err != nil {
		return nil, err
	}

	params := getParamsTest(cfg)

	client := NewConfigureClient(params...)

	return client, nil
}

func (i *Initializer) run(ejs *EJS) error {
	err := i.client.Clear(ejs)

	if err != nil {
		return err
	}

	err = i.client.Create(ejs)

	if err != nil {
		return err
	}

	return nil
}

// NewInitializer creates new Initializer via test. Test is defined as namespace (like unix-path a/b/c/d with root of
// For example:
// - namespace: tos/success
// - testName: get-enriched-order-items
// - total: ./test-integration/mountebank/ejs/tos/success/get-enriched-order-items.ejs.
func NewInitializer(namespace, testName string) (*Initializer, error) {
	client, err := getConfigureClient()

	if err != nil {
		return nil, err
	}

	return &Initializer{
		namespace: namespace,
		testName:  testName,
		client:    client,
	}, nil
}

// Exec initialize of mountebank mock server via test ejs file.
func (i *Initializer) Exec() error {
	ejs, err := getEJS(i.namespace, i.testName)
	if err != nil {
		return err
	}
	err = i.run(ejs)
	if err != nil {
		return err
	}

	return nil
}

// Close delete mock service by port.
func (i *Initializer) Close() error {
	ejs, err := getEJS(i.namespace, i.testName)

	if err != nil {
		return err
	}

	err = i.client.Clear(ejs)

	if err != nil {
		return err
	}

	return nil
}
