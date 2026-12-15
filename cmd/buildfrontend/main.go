package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func main() {
	preview := flag.Bool("preview", false, "also create frontend/vorschau with test data")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected positional arguments")
		os.Exit(2)
	}

	if err := build(*preview); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func build(preview bool) (buildErr error) {
	root, err := findProjectRoot()
	if err != nil {
		return err
	}

	frontend := filepath.Join(root, "frontend")
	temp, err := os.MkdirTemp("", "playbook-frontend-build-*")
	if err != nil {
		return fmt.Errorf("create temporary build directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(temp); err != nil {
			buildErr = errors.Join(buildErr, fmt.Errorf("remove temporary build directory: %w", err))
		}
	}()

	if err := compileTypeScript(frontend, temp); err != nil {
		return err
	}

	dist := filepath.Join(frontend, "dist")
	if err := os.MkdirAll(filepath.Join(dist, "assets"), 0755); err != nil {
		return fmt.Errorf("create dist asset directory: %w", err)
	}
	if err := copyFile(
		filepath.Join(temp, "src", "programmheft.js"),
		filepath.Join(dist, "programmheft.js"),
	); err != nil {
		return fmt.Errorf("copy compiled frontend: %w", err)
	}
	if err := copyFile(
		filepath.Join(frontend, "src", "index.html"),
		filepath.Join(dist, "index.html"),
	); err != nil {
		return fmt.Errorf("copy frontend HTML: %w", err)
	}
	if err := copyTree(
		filepath.Join(frontend, "src", "assets"),
		filepath.Join(dist, "assets"),
	); err != nil {
		return fmt.Errorf("copy frontend assets: %w", err)
	}
	fmt.Println("frontend/dist updated")

	if preview {
		if err := createPreview(frontend, dist); err != nil {
			return err
		}
		fmt.Println("frontend/vorschau created")
	}
	return nil
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("check for go.mod in %s: %w", dir, err)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find project root (go.mod) above %s", dir)
		}
		dir = parent
	}
}

func compileTypeScript(frontend, outputDir string) error {
	args := []string{
		"-p", filepath.Join(frontend, "tsconfig.json"),
		"--noEmit", "false",
		"--outDir", outputDir,
		"--rootDir", frontend,
	}

	var command *exec.Cmd
	if runtime.GOOS == "windows" {
		commandArgs := append([]string{"/d", "/c", "tsc"}, args...)
		command = exec.Command("cmd.exe", commandArgs...)
	} else {
		command = exec.Command("tsc", args...)
	}
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("TypeScript compilation failed (ensure tsc is on PATH): %w", err)
	}
	return nil
}

func createPreview(frontend, dist string) error {
	preview := filepath.Join(frontend, "vorschau")
	if err := os.RemoveAll(preview); err != nil {
		return fmt.Errorf("remove old preview: %w", err)
	}
	if err := copyTree(dist, preview); err != nil {
		return fmt.Errorf("copy dist to preview: %w", err)
	}
	if err := copyFile(
		filepath.Join(frontend, "testdaten", "content.json"),
		filepath.Join(preview, "content.json"),
	); err != nil {
		return fmt.Errorf("copy preview content: %w", err)
	}
	if err := copyTree(
		filepath.Join(frontend, "testdaten", "media"),
		filepath.Join(preview, "media"),
	); err != nil {
		return fmt.Errorf("copy preview media: %w", err)
	}
	return nil
}

func copyTree(source, destination string) error {
	return filepath.WalkDir(source, func(sourcePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, sourcePath)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		if entry.Name() == ".gitkeep" {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return copyFile(sourcePath, target)
	})
}

func copyFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()

	info, err := input.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", source)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}

	output, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	return nil
}
