package main

import (
	"embed"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"log"
	"os"
	"path"
	"reflect"
	"strings"
	"uuid"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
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
	Components []Component
}

type Component interface {
	Editor() (name string, editor fyne.CanvasObject)
	Upload(dirPath string) error
}

func marshal[T Component](c T) ([]byte, error) {
	ty := reflect.TypeOf(c).Elem()



	return json.Marshal(&struct {
		Type string
		*T
	}{
		ty.Name(),
		(*Alias)(t),
	})
}

type RichText struct {
	Content string
}

func (t *RichText) Editor() (name string, editor fyne.CanvasObject) {
	entry := widget.NewMultiLineEntry()
	entry.Text = t.Content

	entry.OnChanged = func(s string) {
		t.Content = s
	}

	return "Rich Text", entry
}
func (t *RichText) Upload(dirPath string) error {
	return nil
}
func (t *RichText) MarshalJSON() ([]byte, error) {
	type Alias RichText

	ty := reflect.TypeOf(t).Elem()

	return json.Marshal(&struct {
		Title string
		*Alias
	}{
		ty.Name(),
		(*Alias)(t)})
}

type Image struct {
	Path        string
	Description string
}

func (i *Image) Editor() (name string, editor fyne.CanvasObject) {
	button := widget.NewButton("Select Image...", func() {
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

		i.Path = file
	})

	description := widget.NewMultiLineEntry()
	description.Text = i.Description
	description.PlaceHolder = "Description"

	description.OnChanged = func(s string) {
		i.Description = s
	}

	return "Image", container.NewVBox(button, description)
}
func (i *Image) Upload(dirPath string) error {
	file, err := os.ReadFile(i.Path)
	if err != nil {
		return err
	}

	i.Path = NewMediaPath(i.Path)

	err = os.WriteFile(path.Join(dirPath, i.Path), file, 0755)
	if err != nil {
		return err
	}

	return nil
}

type Gallery struct {
	Images []*Image
}

func (g *Gallery) Editor() (name string, editor fyne.CanvasObject) {
	galleryForm := widget.NewForm()

	button := widget.NewButton("Add Image...", func() {
		image := &Image{}
		galleryForm.Append(image.Editor())
		g.Images = append(g.Images, image)
	})

	galleryForm.Append("", button)

	return "Gallery", galleryForm
}
func (g *Gallery) Upload(dirPath string) error {
	var err error
	for _, i := range g.Images {
		err = i.Upload(dirPath)
	}

	return err
}

var contentTypes = []reflect.Type{
	reflect.TypeFor[RichText](),
	reflect.TypeFor[Image](),
	reflect.TypeFor[Gallery](),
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

func createEditor(play Play) *widget.Form {
	form := widget.NewForm()

	createTitleEntry(form, play.Title, func(s string) {
		play.Title = s
	})

	pageEditor := func(page *Page) {
		pageForm := widget.NewForm()
		createTitleEntry(pageForm, page.Title, func(s string) {
			page.Title = s
		})

		form.Append("", pageForm)

		for _, component := range page.Components {
			pageForm.Append(component.Editor())
		}

		buttonList := []fyne.CanvasObject{}

		for _, contentType := range contentTypes {
			newValue := reflect.New(contentType)

			value, ok := reflect.TypeAssert[Component](newValue)
			if !ok {
				continue
			}

			name, _ := value.Editor()
			buttonList = append(buttonList, widget.NewButton(name, func() {
				_, editor := value.Editor()
				page.Components = append(page.Components, value)
				pageForm.Append(name, editor)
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

	form.OnSubmit = func() {
		err := Scaffold(play)
		if err != nil {
			log.Println(err)
		}
		update()
	}

	return form
}
