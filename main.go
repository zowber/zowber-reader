package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	html2md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/mmcdole/gofeed"
)

type viewMode int

const (
	listView viewMode = iota
	articleView
)

type model struct {
	choices  []*gofeed.Item
	cursor   int
	selected map[int]struct{}
	width    int
	height   int
	mode     viewMode
	scroll   int
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Can't run program: %v", err)
		os.Exit(1)
	}
}

func getFeed() *gofeed.Feed {
	feedparser := gofeed.NewParser()
	feed, _ := feedparser.ParseURL("https://www.smashingmagazine.com/feed")

	return feed
}

func initialModel() model {
	feed := getFeed()
	items := feed.Items
	if len(items) > 10 {
		items = items[:10]
	}

	return model{
		choices:  items,
		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		case "enter", "space":
			if m.mode == listView && len(m.choices) > 0 {
				m.mode = articleView
			}

		case "esc", "backspace":
			if m.mode == articleView {
				m.mode = listView
			}

		case "pgup":
			if m.mode == articleView {
				m.scroll -= m.height - 2
				if m.scroll < 0 {
					m.scroll = 0

				}
			}

		case "pgdown":
			if m.mode == articleView {
				m.scroll += m.height - 2
			}

		}
	}
	return m, nil
}

func (m model) View() tea.View {

	if m.mode == articleView {
		choice := m.choices[m.cursor]

		s := choice.Title + "\n\n"

		if choice.Content != "" {

			converter := html2md.NewConverter("", true, nil)

			markdown, err := converter.ConvertString(choice.Content)
			if err != nil {
				log.Println("Error", err)
			}

			out, err := glamour.Render(markdown, "dark")
			if err != nil {
				log.Println("Error", err)
			}

			s += out
		} else {
			s += "No content to display"
		}

		s += "\n\nPress esc or backspace to go back."

		lines := strings.Split(s, "\n")

		start := m.scroll
		if start > len(lines) {
			start = len(lines)
		}

		end := start + m.height - 1
		if end > len(lines) {
			end = len(lines)
		}

		s = strings.Join(lines[start:end], "\n")

		v := tea.NewView(s)
		v.AltScreen = true

		return v
	}

	s := "Choose something to read\n\n"

	for i, choice := range m.choices {

		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		s += fmt.Sprintf("%s %s\n", cursor, choice.Title)
		s += fmt.Sprintf("  Date: %s   Author: %s\n\n", choice.PublishedParsed, choice.Author.Name)

	}

	s += "\nCtrl+c or q to quit.\n"

	//s += fmt.Sprintf("\n\n%s", getFeed().Items[0].Title)

	v := tea.NewView(s)
	v.AltScreen = true
	return v
}
