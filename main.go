package main

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	dataFile   = "notes.json"
	configFile = "meat-proxy-config.json"
)

type Config struct {
	Theme int `json:"theme"`
}

var notes []string
var cur int

type Theme map[string]string

var themes = []Theme{
	{"colorBg": "#1e1e2e", "colorNormal": "#ffffff", "colorAccent": "#ff004c"}, // meat-proxy default
	{"colorBg": "#fdf6e3", "colorNormal": "#657b83", "colorAccent": "#93a1a1"}, // solarized light
	{"colorBg": "#000000", "colorNormal": "#ffffff", "colorAccent": "#ffffff"}, // bw
}

var themeIdx int

func getThemeColor(colorType string) tcell.Color {
	return tcell.GetColor(themes[themeIdx][colorType])
}

func load() {
	a, err := os.ReadFile(dataFile)

	if err != nil { //TODO Maybe trigger some errors? //Maybe crash the whole thing?
		return
	}

	json.Unmarshal(a, &notes)

	b, err2 := os.ReadFile(configFile)

	if err2 != nil { //TODO???
		return
	}

	var config Config

	if json.Unmarshal(b, &config) == nil && config.Theme >= 0 && config.Theme < len(themes) {
		themeIdx = config.Theme
	}
}

func save() {
	b, _ := json.Marshal(notes)
	os.WriteFile(dataFile, b, 0o644)
}

func getNoteTitle(s string) string {
	t := strings.SplitN(s, "\n", 2)[0]

	if t == "" {
		return "<empty>"
	}

	return t
}

func saveConfig() {
	b, _ := json.Marshal(Config{Theme: themeIdx})
	os.WriteFile(configFile, b, 0o644)
}

func main() {
	load()

	app := tview.NewApplication()

	header := tview.NewTextView().SetTextColor(getThemeColor("colorAccent")).SetTextAlign(tview.AlignCenter).SetText("MEAT-PROXY")

	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true).SetTitle(" Notes ")

	fileName := tview.NewInputField()
	fileName.SetBorder(true).SetTitle(" Filename ")

	editor := tview.NewTextArea()
	editor.SetBorder(true).SetTitle(" Edit ")

	right := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(fileName, 3, 0, false). // 3 rows: border + 1 line of text + border
		AddItem(editor, 0, 1, false)

	top := tview.NewFlex().AddItem(list, 40, 0, true).AddItem(right, 0, 1, false)

	location := tview.NewInputField()
	location.SetBorder(true).SetTitle(" Location ")

	help := tview.NewTextView().SetText("Shift + Tab: Switch panel focus | N: New note | Delete: Remove note | T: change theme")

	spacer1 := tview.NewBox()
	spacer2 := tview.NewBox()

	bottom := tview.NewFlex().
		AddItem(spacer1, 1, 0, false).
		AddItem(spacer2, 1, 0, false).
		AddItem(help, 0, 1, false)

	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(top, 0, 1, true).
		AddItem(location, 3, 0, false).
		AddItem(bottom, 1, 0, false)

	order := []tview.Primitive{list, fileName, editor, location} //TABCYCLE?

	refresh := func() {
		curAux := cur // remember before Clear/AddItem overwrite it
		list.Clear()

		for _, n := range notes {
			list.AddItem(getNoteTitle(n), "", 0, nil)
		}

		cur = curAux // restore - so we can focus the newly added note!

		if len(notes) > 0 {
			list.SetCurrentItem(cur)
			editor.SetText(notes[cur], true)

			return
		}

		editor.SetText("", true)
	}

	list.SetChangedFunc(func(i int, _, _ string, _ rune) {
		if i >= len(notes) {
			return
		}

		cur = i
		editor.SetText(notes[i], true)
	})

	editor.SetChangedFunc(func() {
		if cur >= len(notes) {
			return
		}

		t := editor.GetText()
		notes[cur] = t
		list.SetItemText(cur, getNoteTitle(t), "")

		save()
	})

	doAdd := func() {
		notes = append(notes, "")
		cur = len(notes) - 1

		refresh()
		save()

		app.SetFocus(editor)
	}

	doDelete := func() {
		if len(notes) == 0 {
			return
		}

		notes = append(notes[:cur], notes[cur+1:]...)

		if cur >= len(notes) {
			cur = len(notes) - 1
		}

		if cur < 0 {
			cur = 0
		}

		refresh()
		save()

		app.SetFocus(list)
	}

	doChangeTheme := func() {
		bgColor := getThemeColor("colorBg")
		normalColor := getThemeColor("colorNormal")
		accentColor := getThemeColor("colorAccent")

		header.SetBackgroundColor(bgColor)
		header.SetTextColor(accentColor)

		list.SetBackgroundColor(bgColor)
		list.SetMainTextColor(normalColor)
		list.SetMainTextStyle(tcell.StyleDefault.Background(bgColor).Foreground(normalColor))
		list.SetSelectedBackgroundColor(accentColor)
		list.SetSelectedTextColor(bgColor)

		fileName.SetBackgroundColor(bgColor)
		fileName.SetFieldBackgroundColor(bgColor)
		fileName.SetFieldTextColor(normalColor)

		editor.SetTextStyle(tcell.StyleDefault.Background(bgColor).Foreground(normalColor))

		location.SetBackgroundColor(bgColor)
		location.SetFieldBackgroundColor(bgColor)
		location.SetFieldTextColor(normalColor)

		help.SetBackgroundColor(bgColor)
		help.SetTextColor(normalColor)

		spacer1.SetBackgroundColor(bgColor)
		spacer2.SetBackgroundColor(bgColor)

		for _, element := range []*tview.Box{editor.Box, top.Box, bottom.Box, root.Box} {
			element.SetBackgroundColor(bgColor)
		}

		for _, b := range []*tview.Box{list.Box, fileName.Box, editor.Box, location.Box} {
			b.SetTitleColor(normalColor)
		}
	}

	list.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		if e.Key() == tcell.KeyDelete { // On delete keyboard button press - remove a note
			doDelete()

			return nil
		}

		if e.Rune() == 'n' { // On n keyboard button press - add a new note
			doAdd()

			return nil
		}

		if e.Rune() == 't' { // On y keyboard button press - change theme
			themeIdx = (themeIdx + 1) % len(themes)
			doChangeTheme()
			saveConfig()

			return nil
		}

		return e // Pass other keys through
	})

	app.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		if e.Key() != tcell.KeyBacktab {
			return e
		}

		for i, p := range order {
			if !p.HasFocus() {
				continue
			}

			app.SetFocus(order[(i+1)%len(order)])

			break
		}

		return nil
	})

	borders := []*tview.Box{list.Box, fileName.Box, editor.Box, location.Box}

	app.SetBeforeDrawFunc(func(s tcell.Screen) bool { // Border on focus change color!!
		for i, p := range order {
			c := getThemeColor("colorNormal")

			if p.HasFocus() {
				c = getThemeColor("colorAccent")
			}

			borders[i].SetBorderColor(c)
		}

		return false
	})

	doChangeTheme()
	refresh()

	if err := app.SetRoot(root, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}
}
