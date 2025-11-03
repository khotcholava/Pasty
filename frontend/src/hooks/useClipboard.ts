import { useState, useEffect, useCallback } from "react";
import { ClipboardItem } from "../types/clipboard";
import {
  GetClipboardHistory,
  CopyToClipboard,
  DeleteClipboardItem,
  ClearAllClipboardItems,
} from "../../wailsjs/go/main/App";

export const useClipboard = () => {
  const [items, setItems] = useState<ClipboardItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadHistory = useCallback(async (limit: number = 50) => {
    setLoading(true);
    setError(null);
    try {
      const history = await GetClipboardHistory(limit);
      setItems(history);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to load clipboard history"
      );
      console.error("Error loading clipboard history:", err);
    } finally {
      setLoading(false);
    }
  }, []);

  const copyItem = useCallback(
    async (content: string) => {
      try {
        await CopyToClipboard(content);
        // Reload history after copying to show the new item
        await loadHistory();
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Failed to copy to clipboard"
        );
        console.error("Error copying to clipboard:", err);
        throw err;
      }
    },
    [loadHistory]
  );

  const deleteItem = useCallback(async (id: number) => {
    try {
      await DeleteClipboardItem(id);
      // Remove item from local state
      setItems((prev) => prev.filter((item) => item.id !== id));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete item");
      console.error("Error deleting item:", err);
      throw err;
    }
  }, []);

  const clearAll = useCallback(async () => {
    try {
      await ClearAllClipboardItems();
      setItems([]);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to clear all items"
      );
      console.error("Error clearing all items:", err);
      throw err;
    }
  }, []);

  return {
    items,
    loading,
    error,
    loadHistory,
    copyItem,
    deleteItem,
    clearAll,
  };
};
