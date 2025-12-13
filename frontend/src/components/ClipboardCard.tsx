import React from "react";
import { ClipboardItem } from "../types/clipboard";
import "./ClipboardCard.css";

interface ClipboardCardProps {
  item: ClipboardItem;
  onCopy: (content: string) => void;
  onDelete: (id: number) => void;
  isSelected?: boolean;
}

export const ClipboardCard: React.FC<ClipboardCardProps> = ({
  item,
  onCopy,
  onDelete,
  isSelected = false,
}) => {
  const formatDate = (dateString: string): string => {
    const date = new Date(dateString);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMs / 3600000);
    const diffDays = Math.floor(diffMs / 86400000);

    if (diffMins < 1) return "Just now";
    if (diffMins < 60) return `${diffMins}m ago`;
    if (diffHours < 24) return `${diffHours}h ago`;
    if (diffDays < 7) return `${diffDays}d ago`;

    return date.toLocaleDateString();
  };

  const handleCopy = () => {
    onCopy(item.content);
  };

  const handleDelete = (e: React.MouseEvent) => {
    e.stopPropagation();
    onDelete(item.id);
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter") {
      handleCopy();
    }
  };

  const handleCopyButton = (e: React.MouseEvent) => {
    e.stopPropagation();
    handleCopy();
  };

  return (
    <div
      className={`clipboard-card ${
        isSelected ? "clipboard-card-selected" : ""
      }`}
      onClick={handleCopy}
      onKeyDown={handleKeyDown}
      tabIndex={0}
      role="button"
      aria-label={`Clipboard item: ${item.preview}`}
    >
      <div className="clipboard-card-content">
        <div className="clipboard-card-preview">{item.preview}</div>
        <div className="clipboard-card-meta">
          <span className="clipboard-card-time">
            {formatDate(item.createdAt)}
          </span>
        </div>
      </div>
      <div className="clipboard-card-actions">
        {/* <button 
          className="clipboard-card-button clipboard-card-button-copy"
          onClick={handleCopyButton}
          title="Copy to clipboard"
        >
          Copy
        </button> */}
        <button
          className="clipboard-card-button clipboard-card-button-delete"
          onClick={handleDelete}
          title="Delete"
        >
          Delete
        </button>
      </div>
    </div>
  );
};
