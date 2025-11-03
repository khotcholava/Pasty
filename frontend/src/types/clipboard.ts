// Type definitions for clipboard items and API methods

export interface ClipboardItem {
  id: number;
  content: string;
  contentType: string;
  createdAt: string; // ISO date string
  preview: string;
}

export interface ClipboardAPI {
  GetClipboardHistory(limit: number): Promise<ClipboardItem[]>;
  CopyToClipboard(content: string): Promise<void>;
  DeleteClipboardItem(id: number): Promise<void>;
  ClearAllClipboardItems(): Promise<void>;
}

