import axios, { AxiosError } from "axios";
import type { AxiosRequestConfig } from "axios";

// Criar instância customizada do Axios
export const apiClient = axios.create({
  timeout: 120000, // 2 minutos em milissegundos
  headers: {
    "Content-Type": "application/json",
  },
});

// Configuração de retry
const MAX_RETRIES = 3;
const INITIAL_BACKOFF = 1000; // 1 segundo

// Função auxiliar para calcular delay com backoff exponencial
const getBackoffDelay = (retryCount: number): number => {
  return INITIAL_BACKOFF * Math.pow(2, retryCount - 1);
};

// Função auxiliar para verificar se erro é retryable
const isRetryableError = (error: AxiosError): boolean => {
  // Retry em erros de rede ou erros 5xx do servidor
  if (!error.response) {
    // Erros de rede (sem resposta)
    return true;
  }

  const status = error.response.status;
  // Retry em erros 5xx (erros do servidor)
  return status >= 500 && status < 600;
};

// Função auxiliar para delay
const delay = (ms: number): Promise<void> => {
  return new Promise((resolve) => setTimeout(resolve, ms));
};

// Interceptor de resposta para retry automático
apiClient.interceptors.response.use(
  // Em caso de sucesso, apenas retorna a resposta
  (response) => response,

  // Em caso de erro, implementa lógica de retry
  async (error: AxiosError) => {
    const config = error.config as AxiosRequestConfig & {
      _retryCount?: number;
    };

    // Inicializar contador de retry se não existir
    if (!config._retryCount) {
      config._retryCount = 0;
    }

    // Verificar se deve fazer retry
    const shouldRetry =
      isRetryableError(error) && config._retryCount < MAX_RETRIES;

    if (shouldRetry) {
      config._retryCount++;

      // Calcular delay com backoff exponencial
      const backoffDelay = getBackoffDelay(config._retryCount);

      console.log(
        `Retry ${config._retryCount}/${MAX_RETRIES} após ${backoffDelay}ms...`,
        error.message
      );

      // Aguardar antes de tentar novamente
      await delay(backoffDelay);

      // Tentar novamente
      return apiClient(config);
    }

    // Se não deve fazer retry ou excedeu o máximo, rejeita o erro
    return Promise.reject(error);
  }
);

export default apiClient;
