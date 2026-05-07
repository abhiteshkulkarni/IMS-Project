import React from 'react';
import { Link } from 'react-router-dom';
import './Navbar.css';

const Navbar: React.FC = () => {
  return (
    <nav className="navbar">
      <Link to="/" className="navbar-brand">IMS Dashboard</Link>
      <div className="navbar-links">
        <Link to="/">Live Feed</Link>
      </div>
    </nav>
  );
};

export default Navbar;
