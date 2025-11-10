// Tipos de blocos que a API pode retornar
export interface APIBlock {
  type: "text" | "code" | "image" | "link" | "table";
  content?: string;
  language?: string; // para type: "code"
  url?: string; // para type: "image"
  alt?: string; // para type: "image"
  href?: string; // para type: "link"
}

// Resposta da API
export interface APIResponse {
  blocks: APIBlock[];
}

// Estados das requisições (usando const ao invés de enum para compatibilidade)
export const RequestStatus = {
  Idle: "idle",
  Loading: "loading",
  Success: "success",
  Error: "error"
} as const;

export type RequestStatus = typeof RequestStatus[keyof typeof RequestStatus];

// Mensagem no formato Chat
export interface ChatMessage {
  id: string;
  role: "user" | "assistant" | "system";
  content: string | APIBlock[];
  timestamp: Date;
}

// Interface da janela de teste
export interface TestWindow {
  id: string;
  title: string;
  number: number;
  url: string;
  messages: ChatMessage[];
  status: RequestStatus;
  error?: string;
  abortController?: AbortController;
}

// Erro da API
export interface APIError {
  message: string;
  code?: string;
  details?: unknown;
}

// Payload enviado para a API
export interface APIRequest {
  prompt: string;
}
