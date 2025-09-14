import { useState, useEffect, useCallback } from 'react';
import './App.css';
import { 
  AddTask, 
  GetTasks, 
  ToggleTask, 
  DeleteTask, 
  UpdateTask, 
  GetTaskStats 
} from "../wailsjs/go/main/App";
import TaskForm from './components/TaskForm';
import TaskList from './components/TaskList';
import FilterBar from './components/FilterBar';
import StatsBar from './components/StatsBar';
import Header from './components/Header';

function App() {
  const [tasks, setTasks] = useState([]);
  const [filter, setFilter] = useState({ status: 'all', priority: 'all', date: 'all' });
  const [sortBy, setSortBy] = useState('createdAt');
  const [theme, setTheme] = useState('light');
  const [stats, setStats] = useState({ total: 0, active: 0, completed: 0 });
  const [isReady, setIsReady] = useState(false);

  // Check if Wails runtime is ready
  useEffect(() => {
    const checkRuntime = () => {
      if (window.go && window.go.main && window.go.main.App) {
        console.log('Wails runtime is ready!');
        setIsReady(true);
      } else {
        console.log('Waiting for Wails runtime...');
        setTimeout(checkRuntime, 100);
      }
    };
    
    // Start checking immediately
    checkRuntime();
  }, []);

  // Load tasks when filter or sort changes
  useEffect(() => {
    if (isReady) {
      loadTasks();
    }
  }, [filter, sortBy, isReady]);

  const loadTasks = useCallback(async () => {
    if (!isReady) {
      console.log('Not ready yet, skipping loadTasks');
      return;
    }
    
    try {
      console.log('Loading tasks with filter:', filter, 'sortBy:', sortBy);
      
      // Check if Wails runtime is still available
      if (!window.go || !window.go.main || !window.go.main.App) {
        console.error('Wails runtime not available');
        return;
      }
      
      const tasksData = await GetTasks(filter, sortBy);
      console.log('Tasks loaded:', tasksData);
      setTasks(tasksData || []);
      
      const statsData = await GetTaskStats();
      console.log('Stats loaded:', statsData);
      setStats(statsData || { total: 0, active: 0, completed: 0 });
    } catch (error) {
      console.error('Error loading tasks:', error);
      const errorMessage = error?.message || error?.toString() || 'Unknown error occurred';
      console.error('Error details:', errorMessage);
      // Set empty state on error
      setTasks([]);
      setStats({ total: 0, active: 0, completed: 0 });
    }
  }, [isReady, filter, sortBy]);

  const handleAddTask = useCallback(async (taskData) => {
    if (!isReady) return;
    
    try {
      console.log('Adding task:', taskData);
      let dueDate = null;
      if (taskData.dueDate && taskData.dueDate.trim() !== '') {
        dueDate = new Date(taskData.dueDate);
      }
      console.log('Calling AddTask with:', taskData.title, taskData.description, taskData.priority, dueDate);
      await AddTask(taskData.title, taskData.description, taskData.priority, dueDate);
      await loadTasks();
    } catch (error) {
      console.error('Error adding task:', error);
      const errorMessage = error?.message || error?.toString() || 'Unknown error occurred';
      alert('Error adding task: ' + errorMessage);
    }
  }, [isReady, loadTasks]);

  const handleToggleTask = useCallback(async (id) => {
    if (!isReady) return;
    
    try {
      console.log('Toggling task:', id);
      await ToggleTask(id);
      await loadTasks();
    } catch (error) {
      console.error('Error toggling task:', error);
      alert('Error updating task: ' + error.message);
    }
  }, [isReady, loadTasks]);

  const handleDeleteTask = useCallback(async (id) => {
    if (!isReady) return;
    
    if (window.confirm('Are you sure you want to delete this task?')) {
      try {
        console.log('Deleting task:', id);
        await DeleteTask(id);
        await loadTasks();
      } catch (error) {
        console.error('Error deleting task:', error);
        alert('Error deleting task: ' + error.message);
      }
    }
  }, [isReady, loadTasks]);

  const handleUpdateTask = useCallback(async (id, taskData) => {
    if (!isReady) return;
    
    try {
      console.log('Updating task:', id, taskData);
      const dueDate = taskData.dueDate ? new Date(taskData.dueDate) : null;
      await UpdateTask(id, taskData.title, taskData.description, taskData.priority, dueDate);
      await loadTasks();
    } catch (error) {
      console.error('Error updating task:', error);
      alert('Error updating task: ' + error.message);
    }
  }, [isReady, loadTasks]);

  const toggleTheme = useCallback(() => {
    setTheme(theme === 'light' ? 'dark' : 'light');
  }, [theme]);

  if (!isReady) {
    return (
      <div className={`app ${theme}`}>
        <div className="loading-screen">
          <div className="loading-spinner"></div>
          <p>Loading Todo App...</p>
        </div>
      </div>
    );
  }

  return (
    <div className={`app ${theme}`}>
      <Header theme={theme} onToggleTheme={toggleTheme} />
      
      <div className="main-content">
        <div className="sidebar">
          <StatsBar stats={stats} />
          <FilterBar 
            filter={filter} 
            onFilterChange={setFilter}
            sortBy={sortBy}
            onSortChange={setSortBy}
          />
        </div>
        
        <div className="content">
          <TaskForm onAddTask={handleAddTask} />
          <TaskList 
            tasks={tasks}
            onToggleTask={handleToggleTask}
            onDeleteTask={handleDeleteTask}
            onUpdateTask={handleUpdateTask}
          />
        </div>
      </div>
    </div>
  );
}

export default App;
