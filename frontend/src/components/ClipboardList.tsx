import React from 'react';
import { ClipboardItem } from '../types/clipboard';
import { ClipboardCard } from './ClipboardCard';
import './ClipboardList.css';

interface ClipboardListProps {
  items: ClipboardItem[];
  loading: boolean;
  onCopy: (content: string) => void;
  onDelete: (id: number) => void;
  selectedIndex?: number;
}

export const ClipboardList: React.FC<ClipboardListProps> = ({ items, loading, onCopy, onDelete, selectedIndex = -1 }) => {
  if (loading) {
    return (
      <div className="clipboard-list-empty">
        <div className="loading-spinner">Loading...</div>
      </div>
    );
  }

  if (items.length === 0) {
    return (
      <div className="clipboard-list-empty">
        <div className="empty-state">
          <h3>No clipboard items yet</h3>
          <p>Copy something to get started!</p>
        </div>
      </div>
    );
  }

  return (
    <div className="clipboard-list">
      {items.map((item, index) => (
        <ClipboardCard
          key={item.id}
          item={item}
          onCopy={onCopy}
          onDelete={onDelete}
          isSelected={index === selectedIndex}
        />
      ))}
    </div>
  );
};

