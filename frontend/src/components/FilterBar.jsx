const FilterBar = ({ filter, onFilterChange, sortBy, onSortChange }) => {
  const handleFilterChange = (key, value) => {
    onFilterChange({ ...filter, [key]: value });
  };

  return (
    <div className="filter-bar">
      <h3 className="filter-title">Filters & Sort</h3>
      
      <div className="filter-group">
        <label className="filter-label">Status</label>
        <select 
          value={filter.status} 
          onChange={(e) => handleFilterChange('status', e.target.value)}
          className="filter-select"
        >
          <option value="all">All Tasks</option>
          <option value="active">Active</option>
          <option value="completed">Completed</option>
        </select>
      </div>

      <div className="filter-group">
        <label className="filter-label">Priority</label>
        <select 
          value={filter.priority} 
          onChange={(e) => handleFilterChange('priority', e.target.value)}
          className="filter-select"
        >
          <option value="all">All Priorities</option>
          <option value="high">High</option>
          <option value="medium">Medium</option>
          <option value="low">Low</option>
        </select>
      </div>

      <div className="filter-group">
        <label className="filter-label">Date</label>
        <select 
          value={filter.date} 
          onChange={(e) => handleFilterChange('date', e.target.value)}
          className="filter-select"
        >
          <option value="all">All Dates</option>
          <option value="today">Today</option>
          <option value="week">This Week</option>
          <option value="overdue">Overdue</option>
        </select>
      </div>

      <div className="filter-group">
        <label className="filter-label">Sort By</label>
        <select 
          value={sortBy} 
          onChange={(e) => onSortChange(e.target.value)}
          className="filter-select"
        >
          <option value="createdAt">Date Created</option>
          <option value="priority">Priority</option>
          <option value="dueDate">Due Date</option>
        </select>
      </div>
    </div>
  );
};

export default FilterBar;