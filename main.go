package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/joho/godotenv"
)

// Flight tracking structures based on aviationstack API
type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Count  int `json:"count"`
	Total  int `json:"total"`
}

type Departure struct {
	Airport         string  `json:"airport"`
	Timezone        string  `json:"timezone"`
	IATA            string  `json:"iata"`
	ICAO            string  `json:"icao"`
	Terminal        string  `json:"terminal"`
	Gate            string  `json:"gate"`
	Delay           *int    `json:"delay"`
	Scheduled       string  `json:"scheduled"`
	Estimated       string  `json:"estimated"`
	Actual          *string `json:"actual"`
	EstimatedRunway *string `json:"estimated_runway"`
	ActualRunway    *string `json:"actual_runway"`
}

type Arrival struct {
	Airport         string  `json:"airport"`
	Timezone        string  `json:"timezone"`
	IATA            string  `json:"iata"`
	ICAO            string  `json:"icao"`
	Terminal        string  `json:"terminal"`
	Gate            string  `json:"gate"`
	Baggage         string  `json:"baggage"`
	Delay           *int    `json:"delay"`
	Scheduled       string  `json:"scheduled"`
	Estimated       string  `json:"estimated"`
	Actual          *string `json:"actual"`
	EstimatedRunway *string `json:"estimated_runway"`
	ActualRunway    *string `json:"actual_runway"`
}

type Airline struct {
	Name string `json:"name"`
	IATA string `json:"iata"`
	ICAO string `json:"icao"`
}

type Flight struct {
	Number     string      `json:"number"`
	IATA       string      `json:"iata"`
	ICAO       string      `json:"icao"`
	Codeshared interface{} `json:"codeshared"`
}

type Aircraft struct {
	Registration string `json:"registration"`
	IATA         string `json:"iata"`
	ICAO         string `json:"icao"`
	ICAO24       string `json:"icao24"`
}

type Live struct {
	Updated         string  `json:"updated"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	Altitude        float64 `json:"altitude"`
	Direction       float64 `json:"direction"`
	SpeedHorizontal float64 `json:"speed_horizontal"`
	SpeedVertical   float64 `json:"speed_vertical"`
	IsGround        bool    `json:"is_ground"`
}

type FlightData struct {
	FlightDate   string    `json:"flight_date"`
	FlightStatus string    `json:"flight_status"`
	Departure    Departure `json:"departure"`
	Arrival      Arrival   `json:"arrival"`
	Airline      Airline   `json:"airline"`
	Flight       Flight    `json:"flight"`
	Aircraft     Aircraft  `json:"aircraft"`
	Live         *Live     `json:"live"`
}

type APIResponse struct {
	Pagination Pagination   `json:"pagination"`
	Data       []FlightData `json:"data"`
}

// Global configuration
var (
	useMockData = flag.Bool("mock", false, "Use mock data instead of API calls")
	flightIATA  = flag.String("flight", "AA1004", "Flight IATA code to track")
	showLive    = flag.Bool("live", false, "Show live tracking data")
)

type model struct {
	loading      bool
	spinner      spinner.Model
	table        table.Model
	data         []FlightData
	err          error
	viewMode     string // "menu", "list", or "detail"
	selected     int
	menuOptions  []string
	menuCursor   int
	trackingType string // "flight", "aircraft", "route"
	searchQuery  string
}

// Mock data based on the provided JSON
func getMockData() APIResponse {
	delay13 := 13
	delay0 := 0
	actualDep := "2019-12-12T04:20:13+00:00"
	runway := "2019-12-12T04:20:13+00:00"

	return APIResponse{
		Pagination: Pagination{
			Limit:  100,
			Offset: 0,
			Count:  100,
			Total:  1669022,
		},
		Data: []FlightData{
			{
				FlightDate:   "2019-12-12",
				FlightStatus: "active",
				Departure: Departure{
					Airport:         "San Francisco International",
					Timezone:        "America/Los_Angeles",
					IATA:            "SFO",
					ICAO:            "KSFO",
					Terminal:        "2",
					Gate:            "D11",
					Delay:           &delay13,
					Scheduled:       "2019-12-12T04:20:00+00:00",
					Estimated:       "2019-12-12T04:20:00+00:00",
					Actual:          &actualDep,
					EstimatedRunway: &runway,
					ActualRunway:    &runway,
				},
				Arrival: Arrival{
					Airport:         "Dallas/Fort Worth International",
					Timezone:        "America/Chicago",
					IATA:            "DFW",
					ICAO:            "KDFW",
					Terminal:        "A",
					Gate:            "A22",
					Baggage:         "A17",
					Delay:           &delay0,
					Scheduled:       "2019-12-12T04:20:00+00:00",
					Estimated:       "2019-12-12T04:20:00+00:00",
					Actual:          nil,
					EstimatedRunway: nil,
					ActualRunway:    nil,
				},
				Airline: Airline{
					Name: "American Airlines",
					IATA: "AA",
					ICAO: "AAL",
				},
				Flight: Flight{
					Number:     "1004",
					IATA:       "AA1004",
					ICAO:       "AAL1004",
					Codeshared: nil,
				},
				Aircraft: Aircraft{
					Registration: "N160AN",
					IATA:         "A321",
					ICAO:         "A321",
					ICAO24:       "A0F1BB",
				},
				Live: &Live{
					Updated:         "2019-12-12T10:00:00+00:00",
					Latitude:        36.28560000,
					Longitude:       -106.80700000,
					Altitude:        8846.820,
					Direction:       114.340,
					SpeedHorizontal: 894.348,
					SpeedVertical:   1.188,
					IsGround:        false,
				},
			},
		},
	}
}

func initialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot

	// Initialize menu options
	menuOptions := []string{
		"Track Flight by Number",
		"Track Aircraft by Registration",
		"Search Flights by Route",
		"Show All Active Flights",
		"Exit",
	}

	// Setup table for menu or flight list view
	t := table.New()

	return model{
		loading:     false,
		spinner:     s,
		table:       t,
		viewMode:    "menu",
		selected:    0,
		menuOptions: menuOptions,
		menuCursor:  0,
	}
}

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

func formatTime(timeStr string) string {
	if timeStr == "" {
		return "N/A"
	}
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return timeStr
	}
	return t.Format("15:04")
}

func formatTimePtr(timeStr *string) string {
	if timeStr == nil {
		return "N/A"
	}
	return formatTime(*timeStr)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case tea.KeyMsg:
		switch m.viewMode {
		case "menu":
			return m.updateMenu(msg)
		case "list":
			return m.updateList(msg)
		case "detail":
			return m.updateDetail(msg)
		}

	case APIResponse:
		m.loading = false
		m.data = msg.Data

		// Only change view mode if we're not already in detail view
		if m.viewMode != "detail" {
			m.viewMode = "list"
		}

		// Setup table based on current view mode
		if m.viewMode == "list" {
			m.setupFlightTable()
			m.updateListView()
		} else if m.viewMode == "detail" && len(m.data) > 0 {
			// Stay in detail view and update with fresh data
			// Make sure selected index is still valid
			if m.selected >= len(m.data) {
				m.selected = 0
			}
			m.updateDetailView()
		}
		return m, nil

	case error:
		m.loading = false
		m.err = msg
		return m, nil
	}

	if !m.loading && m.viewMode != "menu" {
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		if m.menuCursor > 0 {
			m.menuCursor--
		}
	case "down", "j":
		if m.menuCursor < len(m.menuOptions)-1 {
			m.menuCursor++
		}
	case "enter":
		return m.handleMenuSelection()
	}
	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	// TODO: fix this, esc does not work
	case "esc":
		m.viewMode = "menu"
		m.err = nil
		return m, nil
	case "enter":
		if !m.loading && len(m.data) > 0 {
			m.viewMode = "detail"
			m.selected = m.table.Cursor()
			m.updateDetailView()
			return m, nil
		}
	case "r":
		if !m.loading {
			m.loading = true
			return m, tea.Batch(m.spinner.Tick, m.fetchDataForCurrentType())
		}
	}
	return m, nil
}

func (m model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	fmt.Println(msg.String())
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "w":
		m.viewMode = "list"
		m.setupFlightTable()
		m.updateListView()
		return m, nil
	case "r":
		if !m.loading {
			m.loading = true
			return m, tea.Batch(m.spinner.Tick, m.fetchDataForCurrentType())
		}
	}
	return m, nil
}

func (m model) handleMenuSelection() (tea.Model, tea.Cmd) {
	switch m.menuCursor {
	case 0: // Track Flight by Number
		m.trackingType = "flight"
		m.searchQuery = *flightIATA
		m.loading = true
		m.viewMode = "list"
		return m, tea.Batch(m.spinner.Tick, m.fetchDataForCurrentType())
	case 1: // Track Aircraft by Registration
		m.trackingType = "aircraft"
		m.searchQuery = "N160AN" // Default for now
		m.loading = true
		m.viewMode = "list"
		return m, tea.Batch(m.spinner.Tick, m.fetchDataForCurrentType())
	case 2: // Search Flights by Route
		m.trackingType = "route"
		m.searchQuery = "SFO-DFW" // Default for now
		m.loading = true
		m.viewMode = "list"
		return m, tea.Batch(m.spinner.Tick, m.fetchDataForCurrentType())
	case 3: // Show All Active Flights
		m.trackingType = "all"
		m.searchQuery = ""
		m.loading = true
		m.viewMode = "list"
		return m, tea.Batch(m.spinner.Tick, m.fetchDataForCurrentType())
	case 4: // Exit
		return m, tea.Quit
	}
	return m, nil
}

func (m model) fetchDataForCurrentType() tea.Cmd {
	return func() tea.Msg {
		// If no tracking type is set, default to flight
		trackingType := m.trackingType
		if trackingType == "" {
			trackingType = "flight"
		}

		switch trackingType {
		case "flight":
			return fetchFlightData()
		case "aircraft":
			return fetchAircraftData(m.searchQuery)
		case "route":
			return fetchRouteData(m.searchQuery)
		case "all":
			return fetchAllFlights()
		default:
			return fetchFlightData()
		}
	}
}

func (m *model) setupFlightTable() {
	// Setup table for flight list view
	var columns []table.Column
	if *showLive {
		columns = []table.Column{
			{Title: "Flight", Width: 8},
			{Title: "Airline", Width: 20},
			{Title: "Status", Width: 10},
			{Title: "From", Width: 8},
			{Title: "To", Width: 8},
			{Title: "Altitude", Width: 10},
			{Title: "Speed", Width: 8},
			{Title: "Lat/Lon", Width: 18},
		}
	} else {
		columns = []table.Column{
			{Title: "Flight", Width: 8},
			{Title: "Airline", Width: 20},
			{Title: "Status", Width: 10},
			{Title: "From", Width: 25},
			{Title: "To", Width: 25},
			{Title: "Departure", Width: 18},
			{Title: "Arrival", Width: 18},
		}
	}

	m.table = table.New(
		table.WithColumns(columns),
		table.WithRows(nil),
		table.WithFocused(true),
		table.WithHeight(15),
	)

	styles := table.DefaultStyles()
	styles.Header = styles.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Foreground(lipgloss.Color("205"))
	styles.Selected = styles.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57"))

	m.table.SetStyles(styles)
}

func (m *model) updateListView() {
	var rows []table.Row

	for _, flight := range m.data {
		if *showLive && flight.Live != nil {
			rows = append(rows, table.Row{
				flight.Flight.IATA,
				flight.Airline.Name,
				flight.FlightStatus,
				flight.Departure.IATA,
				flight.Arrival.IATA,
				fmt.Sprintf("%.0f ft", flight.Live.Altitude),
				fmt.Sprintf("%.0f kt", flight.Live.SpeedHorizontal),
				fmt.Sprintf("%.4f,%.4f", flight.Live.Latitude, flight.Live.Longitude),
			})
		} else {
			depTime := formatTime(flight.Departure.Scheduled)
			arrTime := formatTime(flight.Arrival.Scheduled)

			rows = append(rows, table.Row{
				flight.Flight.IATA,
				flight.Airline.Name,
				flight.FlightStatus,
				fmt.Sprintf("%s (%s)", flight.Departure.Airport, flight.Departure.IATA),
				fmt.Sprintf("%s (%s)", flight.Arrival.Airport, flight.Arrival.IATA),
				depTime,
				arrTime,
			})
		}
	}

	m.table.SetRows(rows)
}

func (m *model) updateDetailView() {
	if m.selected >= len(m.data) {
		return
	}

	flight := m.data[m.selected]

	rows := []table.Row{
		{"Flight", flight.Flight.IATA},
		{"Airline", flight.Airline.Name},
		{"Status", flight.FlightStatus},
		{"Date", flight.FlightDate},
		{"", ""},
		{"Departure", fmt.Sprintf("%s (%s)", flight.Departure.Airport, flight.Departure.IATA)},
		{"Terminal/Gate", fmt.Sprintf("%s / %s", flight.Departure.Terminal, flight.Departure.Gate)},
		{"Scheduled Dep", formatTime(flight.Departure.Scheduled)},
		{"Actual Dep", formatTimePtr(flight.Departure.Actual)},
		{"", ""},
		{"Arrival", fmt.Sprintf("%s (%s)", flight.Arrival.Airport, flight.Arrival.IATA)},
		{"Terminal/Gate", fmt.Sprintf("%s / %s", flight.Arrival.Terminal, flight.Arrival.Gate)},
		{"Scheduled Arr", formatTime(flight.Arrival.Scheduled)},
		{"Actual Arr", formatTimePtr(flight.Arrival.Actual)},
		{"", ""},
		{"Aircraft", fmt.Sprintf("%s (%s)", flight.Aircraft.IATA, flight.Aircraft.Registration)},
	}

	if flight.Live != nil && *showLive {
		rows = append(rows, []table.Row{
			{"", ""},
			{"Live Tracking", ""},
			{"Latitude", fmt.Sprintf("%.6f", flight.Live.Latitude)},
			{"Longitude", fmt.Sprintf("%.6f", flight.Live.Longitude)},
			{"Altitude", fmt.Sprintf("%.0f ft", flight.Live.Altitude)},
			{"Speed (H)", fmt.Sprintf("%.0f kt", flight.Live.SpeedHorizontal)},
			{"Speed (V)", fmt.Sprintf("%.1f ft/min", flight.Live.SpeedVertical)},
			{"Direction", fmt.Sprintf("%.1f°", flight.Live.Direction)},
			{"On Ground", fmt.Sprintf("%t", flight.Live.IsGround)},
			{"Last Update", formatTime(flight.Live.Updated)},
		}...)
	}

	// Update table for detail view
	m.table = table.New(
		table.WithColumns([]table.Column{{Title: "Field", Width: 20}, {Title: "Value", Width: 50}}),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	styles := table.DefaultStyles()
	styles.Header = styles.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Foreground(lipgloss.Color("205"))
	styles.Selected = styles.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57"))

	m.table.SetStyles(styles)
}

func (m model) View() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63")).Render("✈️  Flight Tracker CLI")

	var subtitle string
	if *useMockData {
		subtitle = lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Render("(Mock Data Mode)")
	} else {
		subtitle = lipgloss.NewStyle().Foreground(lipgloss.Color("246")).Render("(Live Data)")
	}

	switch m.viewMode {
	case "menu":
		return m.renderMenu(title, subtitle)
	case "list":
		return m.renderList(title, subtitle)
	case "detail":
		return m.renderDetail(title, subtitle)
	default:
		return m.renderMenu(title, subtitle)
	}
}

func (m model) renderMenu(title, subtitle string) string {
	header := fmt.Sprintf("%s %s\n\n", title, subtitle)

	menuStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("246")).
		Margin(1, 2)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(true).
		Margin(0, 2)

	var menu strings.Builder
	menu.WriteString("Select an option:\n\n")

	for i, option := range m.menuOptions {
		cursor := "  "
		if i == m.menuCursor {
			cursor = "→ "
			menu.WriteString(selectedStyle.Render(cursor + option))
		} else {
			menu.WriteString(menuStyle.Render(cursor + option))
		}
		menu.WriteString("\n")
	}

	instructions := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(
		"\n\nNavigate: ↑/↓ • Select: Enter • Quit: q")

	return header + menu.String() + instructions
}

func (m model) renderList(title, subtitle string) string {
	if m.loading {
		return fmt.Sprintf("%s %s\n\n%s\n", title, subtitle, m.spinner.View()+" Loading flight data...")
	}

	if m.err != nil {
		return fmt.Sprintf("%s %s\n\nError: %v\n\nPress 'r' to retry, 'esc' for menu, or 'q' to quit.\n", title, subtitle, m.err)
	}

	instructions := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(
		"Navigate: ↑/↓ • Details: Enter • Back to menu: Esc • Refresh: r • Quit: q")

	if len(m.data) == 0 {
		return fmt.Sprintf("%s %s\n\nNo flight data available.\n\n%s", title, subtitle, instructions)
	}

	// Add tracking type info
	var trackingInfo string
	switch m.trackingType {
	case "flight":
		trackingInfo = fmt.Sprintf("Tracking Flight: %s", m.searchQuery)
	case "aircraft":
		trackingInfo = fmt.Sprintf("Tracking Aircraft: %s", m.searchQuery)
	case "route":
		trackingInfo = fmt.Sprintf("Tracking Route: %s", m.searchQuery)
	case "all":
		trackingInfo = "Showing All Active Flights"
	}

	trackingStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("142")).Render(trackingInfo)

	return fmt.Sprintf("%s %s\n%s\n\n%s\n\n%s", title, subtitle, trackingStyle, m.table.View(), instructions)
}

func (m model) renderDetail(title, subtitle string) string {
	if m.loading {
		return fmt.Sprintf("%s %s\n\n%s\n", title, subtitle, m.spinner.View()+" Loading flight data...")
	}

	if m.err != nil {
		return fmt.Sprintf("%s %s\n\nError: %v\n\nPress 'r' to retry, 'esc' for list, or 'q' to quit.\n", title, subtitle, m.err)
	}

	instructions := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(
		"Back to list: Esc • Refresh: r • Quit: q")

	if len(m.data) == 0 {
		return fmt.Sprintf("%s %s\n\nNo flight data available.\n\n%s", title, subtitle, instructions)
	}

	return fmt.Sprintf("%s %s\n\n%s\n\n%s", title, subtitle, m.table.View(), instructions)
}

func fetchFlightData() tea.Msg {
	// Use mock data if flag is set
	if *useMockData {
		// Simulate API delay
		time.Sleep(500 * time.Millisecond)
		log.Println("Using mock data")
		return getMockData()
	}

	_ = godotenv.Load()
	apiKey := os.Getenv("AVIATIONSTACK_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("API key not found in environment variables. Set AVIATIONSTACK_API_KEY or use -mock flag")
	}

	// Build URL with flight IATA parameter
	url := fmt.Sprintf("http://api.aviationstack.com/v1/flights?access_key=%s&flight_iata=%s", apiKey, *flightIATA)

	log.Printf("Fetching flight data for %s from API...", *flightIATA)
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to fetch data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	var result APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Data) == 0 {
		return fmt.Errorf("no flight data found for %s", *flightIATA)
	}

	log.Printf("Successfully fetched %d flight(s)", len(result.Data))
	return result
}

// Placeholder functions for different tracking types
func fetchAircraftData(registration string) tea.Msg {
	if *useMockData {
		time.Sleep(500 * time.Millisecond)
		log.Printf("Using mock data for aircraft: %s", registration)
		return getMockData()
	}

	// TODO: Implement aircraft tracking API call
	return fmt.Errorf("aircraft tracking not yet implemented - use mock mode for testing")
}

func fetchRouteData(route string) tea.Msg {
	if *useMockData {
		time.Sleep(500 * time.Millisecond)
		log.Printf("Using mock data for route: %s", route)
		return getMockData()
	}

	// TODO: Implement route tracking API call
	return fmt.Errorf("route tracking not yet implemented - use mock mode for testing")
}

func fetchAllFlights() tea.Msg {
	if *useMockData {
		time.Sleep(500 * time.Millisecond)
		log.Println("Using mock data for all flights")
		return getMockData()
	}

	// TODO: Implement all flights API call
	return fmt.Errorf("all flights tracking not yet implemented - use mock mode for testing")
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Flight Tracker CLI - Interactive terminal flight tracking\n\n")
	fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Options:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\nExamples:\n")
	fmt.Fprintf(os.Stderr, "  %s -mock                    # Use mock data for testing (recommended)\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s -flight=DL123           # Default flight for quick access\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s -live -mock             # Show live tracking data with mock\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\nMenu Options:\n")
	fmt.Fprintf(os.Stderr, "  1. Track Flight by Number    - Monitor specific flights\n")
	fmt.Fprintf(os.Stderr, "  2. Track Aircraft by Reg     - Follow aircraft movements\n")
	fmt.Fprintf(os.Stderr, "  3. Search Flights by Route   - Monitor route activity\n")
	fmt.Fprintf(os.Stderr, "  4. Show All Active Flights   - Browse current flights\n")
	fmt.Fprintf(os.Stderr, "\nControls:\n")
	fmt.Fprintf(os.Stderr, "  ↑/↓     Navigate menu/flights\n")
	fmt.Fprintf(os.Stderr, "  Enter   Select/View details\n")
	fmt.Fprintf(os.Stderr, "  Esc     Back to previous view\n")
	fmt.Fprintf(os.Stderr, "  r       Refresh data\n")
	fmt.Fprintf(os.Stderr, "  q       Quit\n")
}

func main() {
	flag.Usage = printUsage
	flag.Parse()

	// Show help if requested
	if len(os.Args) > 1 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		printUsage()
		os.Exit(0)
	}

	log.SetOutput(os.Stderr) // Send logs to stderr so they don't interfere with TUI

	if *useMockData {
		log.Println("Starting Flight Tracker CLI in mock mode...")
	} else {
		log.Printf("Starting Flight Tracker CLI for flight %s...", *flightIATA)
	}

	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
