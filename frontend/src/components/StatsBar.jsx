const StatsBar = ({ stats }) => {
  return (
    <div className="stats-bar">
      <h3 className="stats-title">Statistics</h3>
      <div className="stats-grid">
        <div className="stat-item">
          <div className="stat-number">{stats.total}</div>
          <div className="stat-label">Total</div>
        </div>
        <div className="stat-item">
          <div className="stat-number active">{stats.active}</div>
          <div className="stat-label">Active</div>
        </div>
        <div className="stat-item">
          <div className="stat-number completed">{stats.completed}</div>
          <div className="stat-label">Completed</div>
        </div>
      </div>
    </div>
  );
};

export default StatsBar;