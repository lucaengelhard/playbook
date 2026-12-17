package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Playbook")

	var nav *container.Navigation

	playList := container.NewVBox()

	State.OnUpdate(func(p []Play) {
		playList.Objects = []fyne.CanvasObject{}
		for _, play := range p {
			playList.Objects = append(playList.Objects, widget.NewButton(play.Title, func() {
				nav.PushWithTitle(createEditor(w, play, false), play.Title)
			}))
		}
	})

	sidebar := container.NewVScroll(
		container.NewVBox(
			widget.NewButton("Update", func() {
				err := update()
				if err != nil {
					log.Println(err)
					return
				}
			}),
			widget.NewSeparator(),
			playList,
			widget.NewButton("New", func() {
				nav.PushWithTitle(createEditor(w, Play{}, true), "New Play")
			}),
		))

	content := container.NewVBox(widget.NewLabel("Select a Play :)"))
	nav = container.NewNavigationWithTitle(content, "Home")

	split := container.NewHSplit(sidebar, nav)
	split.SetOffset(0.2)

	err := update()
	if err != nil {
		log.Println(err)
	}

	w.SetContent(split)
	w.ShowAndRun()
}
