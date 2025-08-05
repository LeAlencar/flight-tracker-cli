# ✈️ Flight Tracker CLI

A beautiful terminal-based flight tracking application built with Go that provides real-time flight information and live tracking data in an interactive interface.

## 🎯 What it does

Flight Tracker CLI allows you to:
- Track real-time flight information from aviationstack API
- View comprehensive flight details including departure/arrival times, gates, and aircraft info
- Monitor live flight tracking data (altitude, speed, coordinates, direction)
- Navigate through multiple flights with an intuitive terminal interface
- Test and develop without API calls using mock data mode

## 🛠️ Technologies Used

- **[Go](https://golang.org/)** - Core programming language
- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** - Terminal User Interface framework
- **[Lipgloss](https://github.com/charmbracelet/lipgloss)** - Styling and layout for terminal apps
- **[Bubbles](https://github.com/charmbracelet/bubbles)** - TUI components (tables, spinners)
- **[godotenv](https://github.com/joho/godotenv)** - Environment variable management
- **[aviationstack API](https://aviationstack.com/)** - Real-time flight data provider

## 🚀 Getting Started

### Prerequisites

- Go 1.19 or higher
- aviationstack API key (optional - can use mock mode for testing)

### Installation

1. Clone the repository:
```bash
git clone <your-repo-url>
cd flight-tracker-cli
```

2. Install dependencies:
```bash
go mod tidy
```

3. (Optional) Set up your API key:
```bash
echo "AVIATIONSTACK_API_KEY=your_api_key_here" > .env
```

### Usage

#### Basic Commands

```bash
# Run with mock data (perfect for testing)
go run main.go -mock

# Track a specific flight with real API
go run main.go -flight=AA1004

# Show live tracking data
go run main.go -mock -live

# Get help and see all options
go run main.go -h
```

#### Interactive Controls

| Key | Action |
|-----|--------|
| `↑/↓` | Navigate through flights |
| `Enter` | View detailed flight information |
| `Esc` | Return to flight list |
| `r` | Refresh data |
| `q` | Quit application |

#### Command Line Options

- `-mock` - Use mock data instead of API calls (great for development)
- `-flight=CODE` - Specify flight IATA code to track (default: AA1004)
- `-live` - Show live tracking data in table view
- `-h` - Display help and usage examples

## 📱 Features

### 🗂️ List View
- Overview of all tracked flights
- Key information at a glance
- Two modes: Standard flight info or Live tracking data

### 🔍 Detail View
- Comprehensive flight information
- Departure and arrival details with gates and terminals
- Aircraft information and registration
- Live tracking data (when available)
- Real-time position, altitude, and speed

### 🔄 Mock Data Mode
- Perfect for development and testing
- No API key required
- Realistic flight data based on aviationstack API format
- Simulates API response delay

## 🏗️ Project Structure

```
flight-tracker-cli/
├── main.go           # Main application with TUI logic
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
├── .env             # Environment variables (create this)
└── README.md        # This file
```

## 🔮 Next Steps & Roadmap

### Immediate Improvements
- [ ] Add support for multiple flight tracking in one session
- [ ] Implement flight search by route (e.g., SFO → JFK)
- [ ] Add airline and airport lookup functionality
- [ ] Create configuration file for default settings

### Enhanced Features
- [ ] **Historical Data**: View past flight information and performance
- [ ] **Flight Alerts**: Set up notifications for delays or status changes
- [ ] **Route Visualization**: ASCII art flight path representation
- [ ] **Export Data**: Save flight information to JSON/CSV
- [ ] **Caching**: Local cache to reduce API calls and improve performance

### UI/UX Improvements
- [ ] **Themes**: Multiple color schemes and styling options
- [ ] **Filtering**: Filter flights by status, airline, or route
- [ ] **Sorting**: Sort flights by various criteria
- [ ] **Responsive Layout**: Better handling of different terminal sizes
- [ ] **Auto-refresh**: Automatic data updates with configurable intervals

### Technical Enhancements
- [ ] **Rate Limiting**: Implement proper API rate limiting
- [ ] **Error Recovery**: Better error handling and retry mechanisms
- [ ] **Logging**: Structured logging with different levels
- [ ] **Testing**: Comprehensive unit and integration tests
- [ ] **Docker**: Containerization for easy deployment
- [ ] **CI/CD**: Automated testing and release pipeline

### Integration Features
- [ ] **Multiple APIs**: Support for other flight data providers
- [ ] **Weather Integration**: Show weather conditions at airports
- [ ] **Airport Information**: Detailed airport data and facilities
- [ ] **Calendar Integration**: Track flights by date ranges

## 🤝 Contributing

Contributions are welcome! Here are some ways you can help:

1. **Report Bugs**: Open an issue with details about any problems
2. **Feature Requests**: Suggest new features or improvements
3. **Code Contributions**: Submit pull requests for bug fixes or new features
4. **Documentation**: Help improve documentation and examples

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [aviationstack](https://aviationstack.com/) for providing comprehensive flight data API
- [Charm](https://charm.sh/) team for the excellent Bubble Tea TUI framework
- Go community for the robust standard library and ecosystem

---

**Happy Flying!** 🛫

For questions or support, please open an issue on the repository.