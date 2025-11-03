import { useState, useEffect, useRef } from "react";
import "./App.css";
import { useClipboard } from "./hooks/useClipboard";
import { ClipboardList } from "./components/ClipboardList";
import { ClipboardItem } from "./types/clipboard";

function App() {
  const { items, loading, error, loadHistory, copyItem, deleteItem, clearAll } = useClipboard();
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedIndex, setSelectedIndex] = useState(-1);
  const [autoRefresh, setAutoRefresh] = useState(true);
  const searchInputRef = useRef<HTMLInputElement>(null);

  // Load history on mount and set up auto-refresh
  useEffect(() => {
    loadHistory(50);
    
    if (autoRefresh) {
      const interval = setInterval(() => {
        loadHistory(50);
      }, 2000); // Refresh every 2 seconds
      
      return () => clearInterval(interval);
    }
  }, [loadHistory, autoRefresh]);

  // Filter items based on search query
  const filteredItems = items.filter(item =>
    item.content.toLowerCase().includes(searchQuery.toLowerCase()) ||
    item.preview.toLowerCase().includes(searchQuery.toLowerCase())
  );

  // Keyboard navigation
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      // Focus search input on Cmd/Ctrl + K
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
        e.preventDefault();
        searchInputRef.current?.focus();
        return;
      }

      // Don't handle keys if input is focused
      if (document.activeElement === searchInputRef.current) {
        if (e.key === 'Escape') {
          searchInputRef.current?.blur();
        }
        return;
      }

      // Arrow keys navigation (horizontal for row layout)
      if (e.key === 'ArrowRight') {
        e.preventDefault();
        setSelectedIndex(prev => 
          prev < filteredItems.length - 1 ? prev + 1 : prev
        );
      } else if (e.key === 'ArrowLeft') {
        e.preventDefault();
        setSelectedIndex(prev => prev > 0 ? prev - 1 : -1);
      } else if (e.key === 'Enter' && selectedIndex >= 0) {
        e.preventDefault();
        const item = filteredItems[selectedIndex];
        if (item) {
          copyItem(item.content);
        }
      } else if (e.key === 'Delete' && selectedIndex >= 0) {
        e.preventDefault();
        const item = filteredItems[selectedIndex];
        if (item) {
          deleteItem(item.id);
          setSelectedIndex(-1);
        }
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [filteredItems, selectedIndex, copyItem, deleteItem]);

  const handleCopy = async (content: string) => {
    try {
      await copyItem(content);
    } catch (err) {
      console.error('Failed to copy:', err);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteItem(id);
    } catch (err) {
      console.error('Failed to delete:', err);
    }
  };

  return (
    <div id="App">
      <div className="clipboard-manager">
        <div className="clipboard-header">
          <h1 className="clipboard-title">Clipboard History</h1>
          <div className="clipboard-actions">
            {items.length > 0 && (
              <button 
                className="header-button clear-button"
                onClick={clearAll}
                title="Clear all items"
              >
                Clear All
              </button>
            )}
          </div>
        </div>

        <div className="clipboard-search">
          <input
            ref={searchInputRef}
            type="text"
            placeholder="Search clipboard history... (⌘K)"
            value={searchQuery}
            onChange={(e) => {
              setSearchQuery(e.target.value);
              setSelectedIndex(-1);
            }}
            className="search-input"
          />
        </div>

        {error && (
          <div className="error-message">
            {error}
          </div>
        )}

        <ClipboardList
          items={filteredItems}
          loading={loading}
          onCopy={handleCopy}
          onDelete={handleDelete}
          selectedIndex={selectedIndex}
        />

        {filteredItems.length > 0 && selectedIndex >= 0 && (
          <div className="keyboard-hint">
            Press Enter to copy, Delete to remove
          </div>
        )}
      </div>
    </div>
  );
}

export default App;
