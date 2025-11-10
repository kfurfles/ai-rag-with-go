import type { APIBlock, ChatMessage } from "../types";

// Criar mensagem do usuário
export const createUserMessage = (prompt: string): ChatMessage => {
  return {
    id: `user-${Date.now()}-${Math.random()}`,
    role: "user",
    content: prompt,
    timestamp: new Date(),
  };
};

// Criar mensagem de erro
export const createErrorMessage = (error: string): ChatMessage => {
  return {
    id: `error-${Date.now()}-${Math.random()}`,
    role: "system",
    content: `Erro: ${error}`,
    timestamp: new Date(),
  };
};

// Criar mensagem de loading
export const createLoadingMessage = (): ChatMessage => {
  return {
    id: `loading-${Date.now()}-${Math.random()}`,
    role: "assistant",
    content: "Aguardando resposta...",
    timestamp: new Date(),
  };
};

// Criar mensagem de cancelamento
export const createCancelMessage = (): ChatMessage => {
  return {
    id: `cancel-${Date.now()}-${Math.random()}`,
    role: "system",
    content: "Requisição cancelada pelo usuário.",
    timestamp: new Date(),
  };
};

// Converter blocos da API em mensagem do assistente
export const blocksToMessages = (blocks: APIBlock[]): ChatMessage => {
  const messageId = `assistant-${Date.now()}-${Math.random()}`;

  return {
    id: messageId,
    role: "assistant",
    content: blocks,
    timestamp: new Date(),
  };
};
