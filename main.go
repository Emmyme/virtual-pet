package main

import (
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/emmyme/virtual-pet/pet"
)

type model struct {
	pet        *pet.Pet
	status     string
	lastUpdate time.Time
	width      int
	height     int
	petName    string
	petType    string
	step       string
	cursor     int
}

type tickMsg time.Time

func initialModel() model {
	return model{
		lastUpdate: time.Now(),
		step:       "name",
		cursor:     0,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			if m.pet != nil {
				m.pet.StopAutoUpdate()
			}
			return m, tea.Quit
		case "enter":
			if m.step == "name" && m.petName != "" {
				m.step = "type"
				return m, nil
			} else if m.step == "type" {
				if m.cursor == 0 {
					m.petType = "cat"
				} else {
					m.petType = "bunny"
				}
				m.pet = pet.NewPet(m.petName, m.petType)
				m.pet.StartAutoUpdate()
				m.step = "game"
				m.status = "Try interacting with your pet"
				return m, tickCmd()
			}
		case "up", "k":
			if m.step == "type" && m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.step == "type" && m.cursor < 1 {
				m.cursor++
			}
		case "backspace":
			if m.step == "name" && len(m.petName) > 0 {
				m.petName = m.petName[:len(m.petName)-1]
			}
		default:

			if m.step == "name" && len(msg.String()) == 1 {
				m.petName += msg.String()
			}
		}

		// Handle game commands only when in game
		if m.step == "game" {
			switch msg.String() {
			case "f":
				m.status = m.pet.Feed()
			case "p":
				m.pet.Play()
				m.status = "That was fun!"
			case "s":
				m.status = m.pet.Sleep()
			case "t":
				m.pet.Pet()
				m.status = "Thank you!"
			}
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tickMsg:
		if m.step == "game" {
			m.lastUpdate = time.Now()
			if m.pet.WakeMessage != "" {
				m.status = m.pet.WakeMessage
				m.pet.WakeMessage = ""
			}
			return m, tickCmd()
		}
	}
	return m, nil
}

// View function
func (m model) View() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF69B4")).
		Align(lipgloss.Center).
		Margin(1, 0)

	statusStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#87CEEB")).
		Align(lipgloss.Center).
		Margin(0, 0, 1, 0)

	commandsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFE66D")).
		Align(lipgloss.Center).
		Margin(1, 0)

	selectionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFE66D")).
		Align(lipgloss.Center)

	// Render different views
	switch m.step {
	case "name":
		title := titleStyle.Render("Let's adopt a virtual pet!")
		prompt := selectionStyle.Render("Enter your pet's name:")
		nameInput := selectionStyle.Render(fmt.Sprintf("> %s_", m.petName))
		instructions := commandsStyle.Render("Type a name and press Enter to continue")

		content := lipgloss.JoinVertical(
			lipgloss.Center,
			title,
			prompt,
			nameInput,
			instructions,
		)

		return lipgloss.Place(
			m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			addBorder(content),
		)

	case "type":
		title := titleStyle.Render("Choose your pet type:")

		catOption := "Cat"
		bunnyOption := "Bunny"

		if m.cursor == 0 {
			catOption = "> " + catOption + " <"
		} else {
			bunnyOption = "> " + bunnyOption + " <"
		}

		catLine := selectionStyle.Render(catOption)
		bunnyLine := selectionStyle.Render(bunnyOption)
		instructions := commandsStyle.Render("Use ↑↓ arrow keys to select, Enter to confirm")

		content := lipgloss.JoinVertical(
			lipgloss.Center,
			title,
			catLine,
			bunnyLine,
			instructions,
		)

		return lipgloss.Place(
			m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			addBorder(content),
		)

	case "game":
		moodColor := getMoodColor(m.pet.GetMood())
		petColorStyle := lipgloss.NewStyle().Foreground(moodColor)

		title := titleStyle.Render(fmt.Sprintf("%s the %s", m.pet.Name, m.pet.Type))

		statusBars := renderStatusBars(m.pet)

		petArt := renderPetArt(m.pet, petColorStyle)

		// Commands
		commands := commandsStyle.Render(`
  Commands:
  f - Feed    p - Play
  s - Sleep   t - Pet
  q - Quit

Press a key to interact with your pet!
		`)

		status := statusStyle.Render(m.status)

		content := lipgloss.JoinVertical(
			lipgloss.Center,
			title,
			statusBars,
			petArt,
			status,
			commands,
		)

		return lipgloss.Place(
			m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			addBorder(content),
		)
	}

	return ""
}

// Helper functions
func tickCmd() tea.Cmd {
	return tea.Every(time.Second*5, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func getMoodColor(mood string) lipgloss.Color {
	return lipgloss.Color("#87CEEB")
}

func getStatusColor(value int) lipgloss.Color {
	if value >= 70 {
		return lipgloss.Color("#98FB98") // Mint green
	} else if value >= 40 {
		return lipgloss.Color("#FFE66D") // Yellow
	} else {
		return lipgloss.Color("#FF6B6B") // Red
	}
}

func renderStatusBars(p *pet.Pet) string {
	barStyle := lipgloss.NewStyle().Margin(0, 0, 1, 0)

	hungerColor := getStatusColor(p.Hunger)
	happinessColor := getStatusColor(p.Happiness)
	energyColor := getStatusColor(p.Energy)

	hungerBar := lipgloss.NewStyle().Foreground(hungerColor).Render(
		fmt.Sprintf("Hunger:    %s", pet.RenderProgressBar(p.Hunger, 100)))
	happinessBar := lipgloss.NewStyle().Foreground(happinessColor).Render(
		fmt.Sprintf("Happiness: %s", pet.RenderProgressBar(p.Happiness, 100)))
	energyBar := lipgloss.NewStyle().Foreground(energyColor).Render(
		fmt.Sprintf("Energy:    %s", pet.RenderProgressBar(p.Energy, 100)))

	return barStyle.Render(lipgloss.JoinVertical(
		lipgloss.Left,
		hungerBar,
		happinessBar,
		energyBar,
	))
}

func addBorder(content string) string {
	return lipgloss.NewStyle().
		Border(lipgloss.Border{
			Top:         "♥ ♥ ♥ ♥ ♥ ",
			Bottom:      "♥ ♥ ♥ ♥ ♥ ",
			Left:        "♥",
			Right:       "♥",
			TopLeft:     " ",
			TopRight:    " ",
			BottomLeft:  " ",
			BottomRight: " ",
		}).
		BorderForeground(lipgloss.Color("#FF69B4")).
		Padding(1, 3).
		Render(content)
}

func renderPetArt(p *pet.Pet, style lipgloss.Style) string {
	var asciiArt map[string][]string
	switch p.Type {
	case "cat":
		asciiArt = pet.CatASCII
	case "bunny":
		asciiArt = pet.BunnyASCII
	default:
		asciiArt = pet.CatASCII
	}

	mood := p.GetMood()
	art := ""
	for _, line := range asciiArt[mood] {
		art += style.Render(line) + "\n"
	}

	return lipgloss.NewStyle().Align(lipgloss.Center).Render(art)
}

func main() {
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
