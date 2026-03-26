package camundamigrator

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"oms_project/internal/infrastructure/omslogger"
	"oms_project/internal/pkg/camunda"
	"oms_project/internal/pkg/camunda/interceptor"
	"os"
	"path"
	"strings"
	"sync"

	camundaclientgo "github.com/citilinkru/camunda-client-go/v3"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

const (
	processKeyAttrName         = "processRef"
	rootDir                    = "docs/camunda"
	deletedProcessedDir string = (rootDir + "/deleted")

	// Хочется подстраховаться, и не заблокироваться в вечном цикле for, если с камундой что-то случится странное
	procDeleteIterationsLimit = 1000
)

func NewCommand(cfg *camunda.Config) *cobra.Command {
	return &cobra.Command{ //nolint:exhaustruct
		Use:   "camunda-migrate",
		Short: "used to apply migrations to camunda",
		RunE: func(cmd *cobra.Command, _ []string) error {
			camundaClient := camunda.New(cmd.Context(), cfg)

			processes, err := camundaClient.GetAllProcesses(nil)
			if err != nil {
				return fmt.Errorf("camundaDeploy: %w", err)
			}

			camundaDeployedProcesses := make(map[string]struct{}, len(processes))
			for _, process := range processes {
				camundaDeployedProcesses[process.Key] = struct{}{}
			}

			filesDeploy, err := os.ReadDir(rootDir)
			if err != nil {
				return fmt.Errorf("camundaDeploy: %w", err)
			}

			filesDeleted, err := os.ReadDir(deletedProcessedDir)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("camundaDeploy: %w", err)
			}

			wgDeploy := &sync.WaitGroup{}
			errsCh := make(chan error, len(filesDeploy))

			for _, f := range filesDeploy {
				if f.IsDir() || strings.HasPrefix(f.Name(), ".") {
					continue
				}

				wgDeploy.Add(1)
				go func(fileName string) {
					defer wgDeploy.Done()

					fileData, gerr := os.Open(path.Join(rootDir, fileName))
					if gerr != nil {
						errsCh <- gerr

						return
					}

					defer fileData.Close()

					procName, gerr := getProcessKeyFromFile(fileData)
					if gerr != nil {
						errsCh <- gerr

						return
					}

					_, gerr = fileData.Seek(0, io.SeekStart)
					if gerr != nil {
						errsCh <- gerr

						return
					}

					deployChangedOnly := false
					// Для восстановления уже удаленных процессов, параметр должен быть равен false ¯\_(ツ)_/¯
					// Иначе камунда не восстановит процесс
					if _, ok := camundaDeployedProcesses[procName]; ok {
						deployChangedOnly = cfg.IsDeployChangedOnly
					}

					omslogger.OtelZapLoggerFromContext(cmd.Context()).Info("trying to deploy process",
						zap.String("procName", procName),
						zap.String("fileName", fileName),
						zap.Bool("deploy_changed_only", deployChangedOnly),
					)

					req := camundaclientgo.ReqDeploymentCreate{ //nolint:exhaustruct
						Resources: map[string]any{
							fileName: fileData,
						},
						DeployChangedOnly: &deployChangedOnly,
					}

					gerr = camundaClient.ProcessDeploy(req)
					if gerr != nil {
						errsCh <- gerr

						return
					}
				}(f.Name())
			}

			wgDeploy.Wait()
			close(errsCh)

			var errs error

			for ferr := range errsCh {
				errs = errors.Join(errs, ferr)
			}

			if errs != nil {
				return fmt.Errorf("camundaDeploy: %w", errs)
			}

			for _, f := range filesDeleted {
				if f.IsDir() || strings.HasPrefix(f.Name(), ".") {
					continue
				}

				ferr := func() error {
					fileData, cerr := os.Open(path.Join(deletedProcessedDir, f.Name()))
					if cerr != nil {
						return fmt.Errorf("camundaDeploy: %w", cerr)
					}

					defer fileData.Close()

					procName, cerr := getProcessKeyFromFile(fileData)
					if cerr != nil {
						return fmt.Errorf("camundaDeploy: %w", cerr)
					}

					omslogger.OtelZapLoggerFromContext(cmd.Context()).Info("trying to delete process",
						zap.String("procName", procName),
						zap.String("fileName", f.Name()),
					)

					// Ручка process delete удаляет за раз только последнюю версию процесса. Нужно грохнуть их все.
					for range procDeleteIterationsLimit {
						cerr = camundaClient.ProcessDelete(
							camundaclientgo.QueryProcessDefinitionBy{ //nolint:exhaustruct
								Key: &procName,
							},
							map[string]string{"cascade": "true"},
						)

						if errors.Is(cerr, interceptor.ErrNotFound) {
							break
						}

						if cerr != nil {
							return fmt.Errorf("camundaDeploy: %w", cerr)
						}
					}

					return nil
				}()

				if ferr != nil {
					return fmt.Errorf("camundaDeploy: %w", ferr)
				}
			}

			return nil
		},
	}
}

func getProcessKeyFromFile(f *os.File) (string, error) {
	d := xml.NewDecoder(f)

	var (
		el xml.StartElement
		ok bool
	)

	for t, _ := d.Token(); t != nil; t, _ = d.Token() {
		if el, ok = t.(xml.StartElement); !ok {
			continue
		}

		for _, attr := range el.Attr {
			if attr.Name.Local == processKeyAttrName {
				return attr.Value, nil
			}
		}
	}

	return "", fmt.Errorf("process key not found in file %s", f.Name())
}
