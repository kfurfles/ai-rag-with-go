import { apiClient } from "../config/axios";
import { AxiosError } from "axios";
import type { APIError, APIRequest, APIResponse } from "../types";

/**
 * Envia um prompt para a API e retorna a resposta
 * @param url - URL da API
 * @param prompt - Prompt a ser enviado
 * @param abortController - Controller para cancelar a requisição
 * @returns Promise com a resposta da API
 */
export const sendPrompt = async (
  url: string,
  prompt: string,
  abortController?: AbortController
): Promise<APIResponse> => {
  try {
    const payload: APIRequest = {
      prompt,
    };

    const response = await apiClient.post<APIResponse>(url, payload, {
      signal: abortController?.signal,
    });

    return response.data;
  } catch (error) {
    // Verificar se foi cancelado pelo usuário
    if (error instanceof Error && error.name === "CanceledError") {
      throw new Error("Requisição cancelada");
    }

    // Tratar erros do Axios
    if (error instanceof Error && "isAxiosError" in error) {
      const axiosError = error as AxiosError<APIError>;

      if (axiosError.response) {
        // Erro com resposta do servidor
        const errorMessage =
          axiosError.response.data?.message ||
          `Erro ${axiosError.response.status}: ${axiosError.response.statusText}`;
        throw new Error(errorMessage);
      } else if (axiosError.request) {
        // Erro de rede (sem resposta)
        throw new Error("Erro de rede: não foi possível conectar ao servidor");
      }
    }

    // Erro genérico
    throw new Error(
      error instanceof Error
        ? error.message
        : "Erro desconhecido ao enviar prompt"
    );
  }
};

/**
 * Valida se uma URL é válida
 * @param url - URL a ser validada
 * @returns true se válida, false caso contrário
 */
export const validateUrl = (url: string): boolean => {
  if (!url || url.trim() === "") {
    return false;
  }

  try {
    new URL(url);
    return true;
  } catch {
    return false;
  }
};

/**
 * Valida se um prompt não está vazio
 * @param prompt - Prompt a ser validado
 * @returns true se válido, false caso contrário
 */
export const validatePrompt = (prompt: string): boolean => {
  return !!prompt && prompt.trim() !== "";
};
