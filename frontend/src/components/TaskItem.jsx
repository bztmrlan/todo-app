import { useState, useEffect } from 'react';
import { Check, X } from 'lucide-react';

const TaskItem = ({ task, onSave, onCancel }) => {
  const [formData, setFormData] = useState({
    title: task.title,
    description: task.description || '',
    priority: task.priority,
    dueDate: task.dueDate ? new Date(task.dueDate).toISOString().slice(0, 16) : ''
  });

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value
    });
  };

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!formData.title.trim()) {
      alert('Please enter a task title');
      return;
    }
    onSave(task.id, formData);
  };

  const handleKeyDown = (e) => {
    if (e.key === 'Escape') {
      onCancel();
    }
  };

  useEffect(() => {
    const handleClickOutside = (e) => {
      if (!e.target.closest('.task-item-edit')) {
        onCancel();
      }
    };

    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, [onCancel]);

  return (
    <form onSubmit={handleSubmit} className="task-item-edit" onKeyDown={handleKeyDown}>
      <div className="edit-form">
        <input
          type="text"
          name="title"
          value={formData.title}
          onChange={handleChange}
          className="edit-input"
          placeholder="Task title..."
          autoFocus
          required
        />

        <textarea
          name="description"
          value={formData.description}
          onChange={handleChange}
          className="edit-textarea"
          placeholder="Description (optional)..."
          rows="2"
        />

        <div className="edit-row">
          <select
            name="priority"
            value={formData.priority}
            onChange={handleChange}
            className="edit-select"
          >
            <option value="low">Low Priority</option>
            <option value="medium">Medium Priority</option>
            <option value="high">High Priority</option>
          </select>

          <input
            type="datetime-local"
            name="dueDate"
            value={formData.dueDate}
            onChange={handleChange}
            className="edit-input"
          />
        </div>

        <div className="edit-actions">
          <button type="submit" className="action-btn save-btn" title="Save">
            <Check size={16} />
          </button>
          <button 
            type="button" 
            className="action-btn cancel-btn" 
            onClick={onCancel}
            title="Cancel"
          >
            <X size={16} />
          </button>
        </div>
      </div>
    </form>
  );
};

export default TaskItem;