import { useState } from 'react';
import { Plus } from 'lucide-react';

const TaskForm = ({ onAddTask }) => {
  const [isExpanded, setIsExpanded] = useState(false);
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    priority: 'medium',
    dueDate: ''
  });

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!formData.title.trim()) {
      alert('Please enter a task title');
      return;
    }

    onAddTask(formData);
    setFormData({
      title: '',
      description: '',
      priority: 'medium',
      dueDate: ''
    });
    setIsExpanded(false);
  };

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value
    });
  };

  return (
    <div className="task-form">
      {!isExpanded ? (
        <button 
          className="add-task-btn"
          onClick={() => setIsExpanded(true)}
        >
          <Plus size={20} />
          Add New Task
        </button>
      ) : (
        <form onSubmit={handleSubmit} className="task-form-content">
          <div className="form-group">
            <input
              type="text"
              name="title"
              placeholder="Task title..."
              value={formData.title}
              onChange={handleChange}
              className="form-input"
              autoFocus
              required
            />
          </div>

          <div className="form-group">
            <textarea
              name="description"
              placeholder="Description (optional)..."
              value={formData.description}
              onChange={handleChange}
              className="form-textarea"
              rows="3"
            />
          </div>

          <div className="form-row">
            <div className="form-group">
              <select
                name="priority"
                value={formData.priority}
                onChange={handleChange}
                className="form-select"
              >
                <option value="low">Low Priority</option>
                <option value="medium">Medium Priority</option>
                <option value="high">High Priority</option>
              </select>
            </div>

            <div className="form-group">
              <input
                type="datetime-local"
                name="dueDate"
                value={formData.dueDate}
                onChange={handleChange}
                className="form-input"
              />
            </div>
          </div>

          <div className="form-actions">
            <button type="submit" className="btn btn-primary">
              Add Task
            </button>
            <button 
              type="button" 
              className="btn btn-secondary"
              onClick={() => setIsExpanded(false)}
            >
              Cancel
            </button>
          </div>
        </form>
      )}
    </div>
  );
};

export default TaskForm;