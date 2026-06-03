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
	choices    []*gofeed.Item
	cursor     int
	listOffset int
	selected   map[int]struct{}
	width      int
	height     int
	mode       viewMode
	scroll     int
}

func main() {
	fmt.Print("\033]0;Zowber Reader\007")

	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Can't run program: %v", err)
		os.Exit(1)
	}
}

func getFeed() *gofeed.Feed {
	feedparser := gofeed.NewParser()

	feed, err := feedparser.ParseURL("https://www.smashingmagazine.com/feed")
	if err != nil {
		log.Println("Error parsing feed:", err)
	}

	return feed
}

func initialModel() model {
	items := getFeed().Items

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

		case "k":
			if m.mode == listView && m.cursor > 0 {
				m.cursor--

				if m.cursor < m.listOffset {
					m.listOffset = m.cursor
				}
			}

		case "j":
			if m.mode == listView && m.cursor < len(m.choices)-1 {
				m.cursor++

				visibleItems := (m.height - 4) / 4
				if visibleItems < 1 {
					visibleItems = 1
				}

				if m.cursor >= m.listOffset+visibleItems {
					m.listOffset = m.cursor - visibleItems + 1
				}
			}

		case "enter", "space":
			if m.mode == listView && len(m.choices) > 0 {
				m.mode = articleView
				m.scroll = 0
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

	// ARTICLE VIEW
	if m.mode == articleView {
		choice := m.choices[m.cursor]

		s := choice.Title + "\n\n"

		content := choice.Content
		if content == "" {
			content = choice.Description
		}

		if content != "" {

			converter := html2md.NewConverter("", true, nil)

			markdown, err := converter.ConvertString(content)
			if err != nil {
				log.Println("Error converting html to markdown:", err)
			}

			out, err := glamour.Render(markdown, "dark")
			if err != nil {
				log.Println("Error rendering markdown:", err)
			}

			lines := strings.Split(out, "\n")

			start := m.scroll
			if start > len(lines) {
				start = len(lines)
			}

			pageHeight := m.height - 4
			if pageHeight < 1 {
				pageHeight = 1
			}

			end := start + pageHeight
			if end > len(lines) {
				end = len(lines)
			}

			out = strings.Join(lines[start:end], "\n")

			s += out
		} else {
			s += "No content to display"
		}

		s += "\n\nBack: esc"

		v := tea.NewView(s)
		v.AltScreen = true

		return v
	}

	// LIST VIEW
	s := "Choose something to read\n\n"

	itemHeight := 4
	visibleItems := (m.height - 4) / itemHeight
	if visibleItems < 1 {
		visibleItems = 1
	}

	start := m.listOffset
	end := start + visibleItems
	if end > len(m.choices) {
		end = len(m.choices)
	}

	for i := start; i < end; i++ {
		choice := m.choices[i]

		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		published := ""
		if choice.PublishedParsed != nil {
			published = choice.PublishedParsed.Format("Jan 2, 2006")
		} else {
			published = "Unknown date"
		}

		author := "Unknown author"
		if choice.Author != nil && choice.Author.Name != "" {
			author = choice.Author.Name
		}

		s += fmt.Sprintf("%s %d. %s\n", cursor, i+1, choice.Title)
		s += fmt.Sprintf("  %s\n", published)
		s += fmt.Sprintf("  %s\n\n", author)
	}

	s += "\nQuit: ctrl+c / q  |  Up/Down: j / k  |  View post: space / enter\n"

	v := tea.NewView(s)
	v.AltScreen = true
	return v
}
