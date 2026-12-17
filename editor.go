package main

import (
	"embed"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"uuid"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/ncruces/zenity"
)

//go:embed all:frontend/dist
var frontendFs embed.FS
var frontendPath = path.Join("frontend", "dist")

type Play struct {
	Title string
	Pages []*Page
}

type Page struct {
	Title      string
	Components []*Component
}

type ComponentType string

const (
	RichText ComponentType = "RichText"
	Image    ComponentType = "Image"
	Gallery  ComponentType = "Gallery"
)

var componentTypes = []ComponentType{RichText, Image, Gallery}

type Component struct {
	Type    ComponentType
	Content string       `json:",omitempty,omitzero"`
	Path    string       `json:",omitempty,omitzero"`
	Images  []*Component `json:",omitempty,omitzero"`
}

func NewComponent(compType ComponentType) *Component {
	component := &Component{Type: compType}
	switch compType {
	case RichText:
		component.Content = ""
	case Image:
		component.Path = ""
		component.Content = ""
	case Gallery:
		component.Images = []*Component{}
	}
	return component
}
func (component *Component) Editor(dirPath string) (title string, editor fyne.CanvasObject) {
	switch component.Type {
	case RichText:
		entry := widget.NewMultiLineEntry()
		entry.Text = component.Content

		entry.OnChanged = func(s string) {
			component.Content = s
		}
		return "Rich Text", entry
	case Image:
		button := widget.NewButton("Select Image...", func() {})
		preview := canvas.NewImageFromFile(component.Path)
		preview.FillMode = canvas.ImageFillContain
		preview.SetMinSize(fyne.NewSize(96, 72))
		if component.Path == "" {
			preview.Hide()
		} else {
			if !filepath.IsAbs(component.Path) {
				preview.File = filepath.Join(dirPath, component.Path)
			}
			button.SetText(filepath.Base(component.Path))
		}

		description := widget.NewMultiLineEntry()
		description.Text = component.Content
		description.PlaceHolder = "Description"

		description.OnChanged = func(s string) {
			component.Content = s
		}

		imageEditor := container.NewVBox(container.NewHBox(preview, button), description)
		button.OnTapped = func() {
			file, err := zenity.SelectFile(
				zenity.FileFilters{
					{
						Name:     "Images",
						Patterns: []string{"*.png", "*.jpg"},
						CaseFold: true,
					},
					{
						Name:     "All Files",
						Patterns: []string{"*"},
						CaseFold: true,
					},
				})

			if err != nil {
				// TODO
				return
			}

			component.Path = file
			preview.File = file
			preview.Show()
			button.SetText(filepath.Base(file))
			imageEditor.Refresh()
		}

		return string(component.Type), imageEditor

	case Gallery:
		galleryForm := widget.NewForm()
		button := widget.NewButton("Add Image...", func() {
			image := &Component{Type: Image}
			galleryForm.Append(image.Editor(dirPath))
			component.Images = append(component.Images, image)
		})

		galleryForm.Append("", button)

		for _, i := range component.Images {
			galleryForm.Append(i.Editor(dirPath))
		}

		return string(component.Type), galleryForm
	}
	return "", nil // TODO what to do on unknown component type?
}
func (component Component) Upload(sourceDir, dirPath string) (*Component, error) {
	switch component.Type {
	case Image:
		if component.Path == "" {
			return nil, errors.New("Select an image before saving")
		}
		sourcePath := component.Path
		savedImage := !filepath.IsAbs(sourcePath)
		if savedImage {
			sourcePath = filepath.Join(sourceDir, sourcePath)
		}

		file, err := os.ReadFile(sourcePath)
		if err != nil {
			return nil, err
		}
		if savedImage && sourceDir == dirPath {
			return &component, nil
		}

		component.Path = NewMediaPath(component.Path)

		err = os.WriteFile(path.Join(dirPath, component.Path), file, 0755)
		if err != nil {
			return nil, err
		}
	case Gallery:
		component.Images = slices.Clone(component.Images)
		for i, image := range component.Images {
			uploaded, err := image.Upload(sourceDir, dirPath)
			if err != nil {
				return nil, err
			}
			component.Images[i] = uploaded
		}
	}

	return &component, nil
}

func uploadFrontendFiles(entries []fs.DirEntry, dirPath string) error {
	for _, entry := range entries {
		if entry.IsDir() {
			// TODO
			continue
		}
		filePath := path.Join(frontendPath, entry.Name())
		file, err := os.ReadFile(filePath)
		if err != nil {
			log.Println("Error while reading template file", err)
			continue
		}

		err = os.WriteFile(path.Join(dirPath, entry.Name()), file, 0755)

		if err != nil {
			return err
		}
	}
	return nil
}

func Scaffold(play Play, sourceDir string) error {
	if play.Title == "" {
		return errors.New("Cannot upload play with empty title :(")
	}

	dirPath := path.Join("plays", play.Title)

	err := os.MkdirAll(path.Join(dirPath, "media"), 0755)
	if err != nil {
		return err
	}
	entries, err := frontendFs.ReadDir(frontendPath)

	err = uploadFrontendFiles(entries, dirPath)
	if err != nil {
		return err
	}

	play.Pages = slices.Clone(play.Pages)
	for i, p := range play.Pages {
		page := *p
		page.Components = slices.Clone(p.Components)
		for j, c := range page.Components {
			uploaded, err := c.Upload(sourceDir, dirPath)
			if err != nil {
				return err
			}
			page.Components[j] = uploaded
		}
		play.Pages[i] = &page
	}

	content, err := json.Marshal(play)
	if err != nil {
		return err
	}
	return os.WriteFile(path.Join(dirPath, "content.json"), content, 0755)

}

func NewMediaPath(p string) string {
	name := filepath.Base(p)
	return path.Join("media", uuid.New().String()+"_"+name)
}

func createTitleEntry(form *widget.Form, text string, onChanged func(s string)) *widget.Entry {
	titleEntry := widget.NewEntry()
	titleEntry.Text = text
	titleEntry.Validator = func(value string) error {
		title := strings.TrimSpace(value)

		if title == "" {
			return errors.New("Title is required")
		}
		if title == "." || title == ".." || strings.ContainsAny(title, "/\\") {
			return errors.New("Invalid title")
		}
		return nil
	}

	titleEntry.OnChanged = onChanged

	form.Append("Title", titleEntry)
	return titleEntry
}

func createEditor(w fyne.Window, play Play, newPlay bool) fyne.CanvasObject {

	form := widget.NewForm()
	wrapper := container.NewVScroll(container.NewPadded(form))
	dirPath := path.Join("plays", play.Title)

	titleEntry := createTitleEntry(form, play.Title, func(s string) {
		play.Title = s
	})

	pageEditor := func(page *Page) {
		spacer := layout.NewSpacer()
		pageForm := widget.NewForm()
		createTitleEntry(pageForm, page.Title, func(s string) {
			page.Title = s
		})

		form.Append("", spacer)
		form.Append("", pageForm)
		form.Append("", spacer)

		for _, component := range page.Components {
			pageForm.Append(component.Editor(dirPath))
		}

		buttonList := []fyne.CanvasObject{}

		for _, compType := range componentTypes {
			name, _ := NewComponent(compType).Editor(dirPath)

			buttonList = append(buttonList, widget.NewButton(name, func() {
				newValue := NewComponent(compType)
				page.Components = append(page.Components, newValue)
				pageForm.Append(newValue.Editor(dirPath))
			}))
		}

		pageForm.Append("Add Item", container.NewHBox(buttonList...))
	}

	for _, page := range play.Pages {
		pageEditor(page)
	}

	form.Append("Add Page", widget.NewButton("New", func() {
		page := &Page{}
		play.Pages = append(play.Pages, page)
		pageEditor(page)
	}))
	initialItems := form.Items

	form.OnSubmit = func() {
		progress := widget.NewProgressBarInfinite()
		saving := dialog.NewCustomWithoutButtons("Saving play...", progress, w)
		saving.Show()

		go func() {
			err := Scaffold(play, dirPath)
			fyne.Do(func() {
				progress.Stop()
				saving.Hide()
				if err != nil {
					dialog.ShowError(err, w)
					return
				}
				update()
				if newPlay {
					play = Play{}
					form.Items = initialItems
					titleEntry.SetText("")
					form.Refresh()
					wrapper.ScrollToTop()
				}
				dialog.ShowInformation("Saved", "Play saved successfully.", w)
			})
		}()
	}
	form.Refresh()

	return wrapper
}
