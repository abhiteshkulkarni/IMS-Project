import React, { ReactNode } from 'react';
import Navbar from './Navbar';
import './Layout.css';

type LayoutProps = {
  children: ReactNode;
};

const Layout: React.FC<LayoutProps> = ({ children }) => {
  return (
    <div className="layout">
      <Navbar />
      <main className="content">{children}</main>
    </div>
  );
};

export default Layout;
