import { useState } from 'react';
import { Check, Trash2, Edit2, Calendar, AlertCircle } from 'lucide-react';
import { format, isToday, isTomorrow, isPast, isThisWeek } from 'date-fns';
import TaskItem from './TaskItem';

const TaskList = ({ tasks, onToggleTask, onDeleteTask, onUpdateTask }) => {
  const [editingId, setEditingId] = useState(null);

  const handleEdit = (id) => {
    setEditingId(id);
  };

  const handleSave = (id, taskData) => {
    onUpdateTask(id, taskData);
    setEditingId(null);
  };

  const handleCancel = () => {
    setEditingId(null);
  };

  const getDueDateInfo = (dueDate) => {
    if (!dueDate) return null;
    
    const date = new Date(dueDate);
    const now = new Date();
    
    if (isPast(date) && !isToday(date)) {
      return { text: 'Overdue', className: 'overdue' };
    } else if (isToday(date)) {
      return { text: 'Today', className: 'today' };
    } else if (isTomorrow(date)) {
      return { text: 'Tomorrow', className: 'tomorrow' };
    } else if (isThisWeek(date)) {
      return { text: 'This week', className: 'this-week' };
    } else {
      return { text: format(date, 'MMM dd'), className: 'future' };
    }
  };

  const getPriorityColor = (priority) => {
    switch (priority) {
      case 'high': return 'priority-high';
      case 'medium': return 'priority-medium';
      case 'low': return 'priority-low';
      default: return 'priority-medium';
    }
  };

  if (tasks.length === 0) {
    return (
      <div className="task-list">
        <div className="empty-state">
          <div className="empty-icon">📝</div>
          <h3>No tasks found</h3>
          <p>Add a new task to get started!</p>
        </div>
      </div>
    );
  }

  return (
    <div className="task-list">
      {tasks.map((task) => (
        <div key={task.id} className={`task-item ${task.completed ? 'completed' : ''}`}>
          <div className="task-main">
            <button
              className={`task-checkbox ${task.completed ? 'checked' : ''}`}
              onClick={() => onToggleTask(task.id)}
            >
              {task.completed && <Check size={16} />}
            </button>

            <div className="task-content">
              {editingId === task.id ? (
                <TaskItem
                  task={task}
                  onSave={handleSave}
                  onCancel={handleCancel}
                />
              ) : (
                <>
                  <div className="task-header">
                    <h4 className={`task-title ${task.completed ? 'strikethrough' : ''}`}>
                      {task.title}
                    </h4>
                    <div className="task-priority">
                      <span className={`priority-badge ${getPriorityColor(task.priority)}`}>
                        {task.priority}
                      </span>
                    </div>
                  </div>

                  {task.description && (
                    <p className={`task-description ${task.completed ? 'strikethrough' : ''}`}>
                      {task.description}
                    </p>
                  )}

                  <div className="task-meta">
                    {task.dueDate && (
                      <div className={`due-date ${getDueDateInfo(task.dueDate)?.className || ''}`}>
                        <Calendar size={14} />
                        <span>{getDueDateInfo(task.dueDate)?.text}</span>
                        {getDueDateInfo(task.dueDate)?.className === 'overdue' && (
                          <AlertCircle size={14} />
                        )}
                      </div>
                    )}
                    <div className="task-created">
                      Created {format(new Date(task.createdAt), 'MMM dd, yyyy')}
                    </div>
                  </div>
                </>
              )}
            </div>
          </div>

          {editingId !== task.id && (
            <div className="task-actions">
              <button
                className="action-btn edit-btn"
                onClick={() => handleEdit(task.id)}
                title="Edit task"
              >
                <Edit2 size={16} />
              </button>
              <button
                className="action-btn delete-btn"
                onClick={() => onDeleteTask(task.id)}
                title="Delete task"
              >
                <Trash2 size={16} />
              </button>
            </div>
          )}
        </div>
      ))}
    </div>
  );
};

export default TaskList;