package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"oms_project/tests/mountebank"
)

var ejsPath = "tests/mountebank/ejs"

type Imposter struct {
	Namespace string
	Tests     []string
}

func (i *Imposter) register() error {
	for _, test := range i.Tests {
		initializer, err := mountebank.NewInitializer(i.Namespace, test)
		if err != nil {
			return fmt.Errorf("create inizializer error %w", err)
		}

		err = initializer.Exec()
		if err != nil {
			return fmt.Errorf("exec inizializer for %s failed %w", test, err)
		}

		log.Printf("%d tests was registered for %s\n", len(i.Tests), i.Namespace)
	}

	return nil
}

func getImpostersRootDirs(path string) []string {
	rootFiles, err := os.ReadDir(path)

	if err != nil {
		panic(err)
	}

	rootDirs := make([]string, 0)

	for _, file := range rootFiles {
		if file.IsDir() {
			rootDirs = append(rootDirs, fmt.Sprintf("%s/%s", ejsPath, file.Name()))
		}
	}

	return rootDirs
}

func fileNameWithoutExt(fileName string) string {
	return fileName[:len(fileName)-len(filepath.Ext(fileName))]
}

func getImpostersInRootDir(rootDir string) []*Imposter {
	impostersInRootDir := make([]*Imposter, 0)

	nameSpaceSubDirs := []string{
		"success",
		"error",
	}

	for _, subDir := range nameSpaceSubDirs {
		subDirPath := fmt.Sprintf("%s/%s", rootDir, subDir)

		if _, err := os.Stat(subDirPath); os.IsNotExist(err) {
			continue
		}

		explodedSubDirPath := strings.Split(subDirPath, "/")
		nameSpaceRoot := explodedSubDirPath[len(explodedSubDirPath)-2]
		nameSpace := fmt.Sprintf("%s/%s", nameSpaceRoot, subDir)
		tests := getTestsInDir(subDirPath)

		imposter := &Imposter{
			Namespace: nameSpace,
			Tests:     tests,
		}

		impostersInRootDir = append(impostersInRootDir, imposter)
	}

	rootTests := getTestsInDir(rootDir)
	if len(rootTests) > 0 {
		explodedRootDirPath := strings.Split(rootDir, "/")
		nameSpaceRoot := explodedRootDirPath[len(explodedRootDirPath)-1]

		imposter := &Imposter{
			Namespace: nameSpaceRoot,
			Tests:     rootTests,
		}

		impostersInRootDir = append(impostersInRootDir, imposter)
	}

	return impostersInRootDir
}

func getTestsInDir(path string) []string {
	entries, err := os.ReadDir(path)

	if err != nil {
		panic(err)
	}

	tests := make([]string, 0)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if filepath.Ext(entry.Name()) != ".ejs" {
			continue
		}

		tests = append(tests, fileNameWithoutExt(entry.Name()))
	}

	return tests
}

func main() {
	imposters := make([]*Imposter, 0)
	impostersRootsDirs := getImpostersRootDirs(ejsPath)

	for _, impostersRootDir := range impostersRootsDirs {
		rootImposters := getImpostersInRootDir(impostersRootDir)
		imposters = append(imposters, rootImposters...)
	}

	for _, imposter := range imposters {
		err := imposter.register()

		if err != nil {
			log.Fatal(fmt.Errorf("register imposter failed %w", err))
		}
	}
}
