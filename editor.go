package main

import (
	"embed"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"log"
	"os"
	"path"
	"strings"
	"uuid"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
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
	Video    ComponentType = "Video"
	Audio    ComponentType = "Audio"
)

var componentTypes = []ComponentType{RichText, Image, Gallery, Video, Audio}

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
	case Video:
		component.Path = ""
		component.Content = ""
	case Audio:
		component.Path = ""
		component.Content = ""
	}
	return component
}
func (component *Component) Editor() (title string, editor fyne.CanvasObject) {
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
			button.Text = file
		}

		if component.Path != "" {
			button.Text = component.Path
		}

		description := widget.NewMultiLineEntry()
		description.Text = component.Content
		description.PlaceHolder = "Description"

		description.OnChanged = func(s string) {
			component.Content = s
		}

		return string(component.Type), container.NewVBox(button, description)
	case Audio:
		button := widget.NewButton("Select Audio...", func() {})
		button.OnTapped = func() {
			file, err := zenity.SelectFile(
				zenity.FileFilters{
					{
						Name:     "Audios",
						Patterns: []string{"*.mp3", "*.ogg", "*.m4a"},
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
			button.Text = file
		}

		if component.Path != "" {
			button.Text = component.Path
		}

		description := widget.NewMultiLineEntry()
		description.Text = component.Content
		description.PlaceHolder = "Description"

		description.OnChanged = func(s string) {
			component.Content = s
		}

		return string(component.Type), container.NewVBox(button, description)
	case Video:
		button := widget.NewButton("Select Video...", func() {})
		button.OnTapped = func() {
			file, err := zenity.SelectFile(
				zenity.FileFilters{
					{
						Name:     "Videos",
						Patterns: []string{"*.mp4"},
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
			button.Text = file
		}

		if component.Path != "" {
			button.Text = component.Path
		}

		description := widget.NewMultiLineEntry()
		description.Text = component.Content
		description.PlaceHolder = "Description"

		description.OnChanged = func(s string) {
			component.Content = s
		}

		return string(component.Type), container.NewVBox(button, description)
	case Gallery:
		galleryForm := widget.NewForm()
		button := widget.NewButton("Add Image...", func() {
			image := &Component{Type: Image}
			galleryForm.Append(image.Editor())
			component.Images = append(component.Images, image)
		})

		galleryForm.Append("", button)

		for _, i := range component.Images {
			galleryForm.Append(i.Editor())
		}

		return string(component.Type), galleryForm
	}
	return "", nil // TODO what to do on unknown component type?
}
func (component *Component) Upload(dirPath string) error {
	switch component.Type {
	case Image:
		file, err := os.ReadFile(component.Path)
		if err != nil {
			return err
		}

		component.Path = NewMediaPath(component.Path)

		err = os.WriteFile(path.Join(dirPath, component.Path), file, 0755)
		if err != nil {
			return err
		}
	case Audio:
		file, err := os.ReadFile(component.Path)
		if err != nil {
			return err
		}

		component.Path = NewMediaPath(component.Path)

		err = os.WriteFile(path.Join(dirPath, component.Path), file, 0755)
		if err != nil {
			return err
		}
	case Video:
		file, err := os.ReadFile(component.Path)
		if err != nil {
			return err
		}

		component.Path = NewMediaPath(component.Path)

		err = os.WriteFile(path.Join(dirPath, component.Path), file, 0755)
		if err != nil {
			return err
		}
	case Gallery:
		for _, i := range component.Images {
			if err := i.Upload(dirPath); err != nil {
				return err
			}
		}
	}

	return nil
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

func Scaffold(play Play) error {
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

	for _, p := range play.Pages {
		for _, c := range p.Components {
			c.Upload(dirPath)
		}
	}

	content, err := json.Marshal(play)
	if err != nil {
		return err
	}
	return os.WriteFile(path.Join(dirPath, "content.json"), content, 0755)

}

func NewMediaPath(p string) string {
	name := path.Base(p)
	return path.Join("media", uuid.New().String()+"_"+name)
}

func createTitleEntry(form *widget.Form, text string, onChanged func(s string)) {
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
}

func createEditor(play Play) fyne.CanvasObject {

	form := widget.NewForm()
	wrapper := container.NewVScroll(container.NewPadded(form))
	pageBox := container.NewHBox()

	createTitleEntry(form, play.Title, func(s string) {
		play.Title = s
	})

	isPageOnScreen := false

	pageEditor := func(page *Page) *widget.Button {
		pageButton := widget.NewButton("new page", nil)
		if page.Title != "" {
			pageButton.Text = page.Title
		}
		if isPageOnScreen {
			l := len(form.Items)
			form.RemoveItem(form.Items[l-1])
			form.RemoveItem(form.Items[l-2])
			form.RemoveItem(form.Items[l-3])
		}
		isPageOnScreen = true

		spacer := layout.NewSpacer()
		pageForm := widget.NewForm()
		createTitleEntry(pageForm, page.Title, func(s string) {
			page.Title = s
			pageButton.Text = s
			form.Refresh()
		})

		form.Append("", spacer)
		form.Append("", pageForm)
		form.Append("", spacer)

		for _, component := range page.Components {
			pageForm.Append(component.Editor())
		}

		buttonList := []fyne.CanvasObject{}

		for _, compType := range componentTypes {
			newValue := NewComponent(compType)
			name, _ := newValue.Editor()

			buttonList = append(buttonList, widget.NewButton(name, func() {
				_, editor := newValue.Editor()
				page.Components = append(page.Components, newValue)
				pageForm.Append(name, editor)
			}))
		}

		pageForm.Append("Add Item", container.NewHBox(buttonList...))

		return pageButton

	}

	form.Append("Pages", pageBox)

	pageBox.Add(widget.NewButton("New", func() {
		page := &Page{}
		play.Pages = append(play.Pages, page)
		pageButton := pageEditor(page)
		pageButton.OnTapped = func() { pageEditor(page) }
		pageBox.Add(pageButton)
	}))
	pageSeparator := widget.NewSeparator()
	pageBox.Add(pageSeparator)

	for _, page := range play.Pages {
		b := pageEditor(page)
		b.OnTapped = func() { pageEditor(page) }
		pageBox.Add(b)
	}

	//pageBox.Refresh()

	form.OnSubmit = func() {
		err := Scaffold(play)
		if err != nil {
			log.Println(err)
		}
		update()
	}

	return wrapper
}
