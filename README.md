# Todo App

App demo video: https://drive.google.com/file/d/12DjdizwQgyQw2_flgZsUYEGDC0JNf9Vr/view?usp=sharing

A modern desktop todo application built with Wails, Go, and React.

## Features

### Core Features (Required)
- ✅ **Task Management**: Create, read, update, and delete tasks
- ✅ **Task Completion**: Mark tasks as completed with visual feedback
- ✅ **Data Persistence**: Tasks are saved between app restarts
- ✅ **Modern UI**: Clean, responsive interface with light/dark themes
- ✅ **Task Validation**: Input validation for task creation
- ✅ **Visual Indicators**: Priority badges, completion status, due dates

### Advanced Features (Bonus)
- ✅ **Priority System**: Low, Medium, High priority levels
- ✅ **Due Dates**: Set and track task deadlines
- ✅ **Filtering**: Filter by status (all/active/completed), priority, and date
- ✅ **Sorting**: Sort by creation date, priority, or due date
- ✅ **Theme Toggle**: Switch between light and dark themes
- ✅ **Responsive Design**: Adapts to different window sizes
- ✅ **Statistics**: View task counts and completion rates
- ✅ **Date Intelligence**: Smart due date indicators (today, tomorrow, overdue, etc.)
- ✅ **PostgreSQL Storage**: Professional database backend with repository pattern
- ✅ **Layered Architecture**: Repository → Service → UseCase pattern



## Installation

### Prerequisites
- Go 1.18 or later
- Node.js 16 or later
- Wails CLI
- PostgreSQL

### Build from Source

1. Clone the repository:
```bash
git clone https://github.com/bztmrlan/todo-app.git
cd todo-app
```

2. Install dependencies:
```bash
# Install Go dependencies
go mod tidy

# Install frontend dependencies
cd frontend
npm install
cd ..
```

3. Generate Wails bindings:
```bash
wails generate module
```

4. Build the application:
```bash
wails build
```

5. Run the application:
```bash
./build/bin/todo-app
```

### Development Mode

To run in development mode with hot reload:

```bash
wails dev
```
