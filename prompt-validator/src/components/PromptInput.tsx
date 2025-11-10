import { useState } from 'react';
import { Box, Textarea, Button, Group } from '@mantine/core';
import { IconSend, IconPlayerStop } from '@tabler/icons-react';
import { useWindowStore } from '../store/useWindowStore';
import { sendPrompt, validateUrl, validatePrompt } from '../services/api';
import {
  createUserMessage,
  blocksToMessages,
  createErrorMessage,
  createCancelMessage,
} from '../utils/messageConverter';
import { RequestStatus } from '../types';
import { notifications } from '@mantine/notifications';

const PromptInput: React.FC = () => {
  const [prompt, setPrompt] = useState('');
  const [isSending, setIsSending] = useState(false);

  const {
    windows,
    addMessage,
    setWindowStatus,
    setWindowError,
    setAbortController,
  } = useWindowStore();

  const handleSend = async () => {
    // Validar prompt
    if (!validatePrompt(prompt)) {
      notifications.show({
        title: 'Prompt vazio',
        message: 'Por favor, insira um prompt para enviar',
        color: 'yellow',
      });
      return;
    }

    // Validar se há pelo menos uma janela com URL válida
    const validWindows = windows.filter((w) => validateUrl(w.url));
    if (validWindows.length === 0) {
      notifications.show({
        title: 'Nenhuma URL válida',
        message: 'Configure pelo menos uma URL válida antes de enviar',
        color: 'yellow',
      });
      return;
    }

    setIsSending(true);

    // Enviar para todas as janelas com URL válida simultaneamente
    const sendPromises = validWindows.map(async (window) => {
      const controller = new AbortController();
      setAbortController(window.id, controller);

      // Adicionar mensagem do usuário
      const userMessage = createUserMessage(prompt);
      addMessage(window.id, userMessage);

      // Atualizar status para loading
      setWindowStatus(window.id, RequestStatus.Loading);
      setWindowError(window.id, undefined);

      try {
        // Enviar prompt
        const response = await sendPrompt(window.url, prompt, controller);

        // Converter blocos em mensagem
        const assistantMessage = blocksToMessages(response.blocks);
        addMessage(window.id, assistantMessage);

        // Atualizar status para sucesso
        setWindowStatus(window.id, RequestStatus.Success);
      } catch (error) {
        // Verificar se foi cancelado
        if (error instanceof Error && error.message === 'Requisição cancelada') {
          const cancelMessage = createCancelMessage();
          addMessage(window.id, cancelMessage);
          setWindowStatus(window.id, RequestStatus.Idle);
        } else {
          // Erro real
          const errorMessage =
            error instanceof Error ? error.message : 'Erro desconhecido';
          const errorMsg = createErrorMessage(errorMessage);
          addMessage(window.id, errorMsg);
          setWindowError(window.id, errorMessage);
          setWindowStatus(window.id, RequestStatus.Error);

          // Mostrar notification apenas uma vez para todos os erros
          notifications.show({
            title: `Erro na ${window.title}`,
            message: errorMessage,
            color: 'red',
          });
        }
      } finally {
        // Limpar AbortController
        setAbortController(window.id, undefined);
      }
    });

    // Aguardar todas as requisições
    await Promise.all(sendPromises);

    // Limpar prompt após enviar
    setPrompt('');
    setIsSending(false);
  };

  const handleCancel = () => {
    // Cancelar todas as requisições em andamento
    windows.forEach((window) => {
      if (window.abortController) {
        window.abortController.abort();
      }
    });
    setIsSending(false);
  };

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  return (
    <Box
      style={{
        position: 'fixed',
        bottom: 0,
        left: 0,
        right: 0,
        backgroundColor: '#fffffe',
        borderTop: '2px solid #2e2f3e',
        padding: '16px',
        boxShadow: '0 -4px 20px rgba(15, 14, 23, 0.15)',
      }}
    >
      <Box style={{ maxWidth: '100%', margin: '0 auto' }}>
        <Group align="flex-end" wrap="nowrap" gap="sm">
          <Textarea
            placeholder="Digite seu prompt aqui... (Enter para enviar, Shift+Enter para nova linha)"
            value={prompt}
            onChange={(e) => setPrompt(e.currentTarget.value)}
            onKeyDown={handleKeyPress}
            disabled={isSending}
            minRows={2}
            maxRows={6}
            autosize
            style={{ flex: 1 }}
            styles={{
              input: {
                color: '#0f0e17',
                borderColor: '#a7a9be',
                backgroundColor: '#fffffe',
                '&::placeholder': { color: '#a7a9be' },
                '&:focus': { borderColor: '#ff8906' }
              }
            }}
          />
          {isSending ? (
            <Button
              leftSection={<IconPlayerStop size={16} />}
              onClick={handleCancel}
              bg="#e53170"
              c="#fffffe"
              styles={{
                root: { '&:hover': { backgroundColor: '#d02060' } }
              }}
            >
              Cancelar
            </Button>
          ) : (
            <Button
              leftSection={<IconSend size={16} />}
              onClick={handleSend}
              disabled={!prompt.trim() || windows.length === 0}
              bg="#ff8906"
              c="#fffffe"
              styles={{
                root: { 
                  '&:hover': { backgroundColor: '#e57805' },
                  '&:disabled': { 
                    backgroundColor: '#a7a9be',
                    color: '#fffffe',
                    opacity: 0.5
                  }
                }
              }}
            >
              Enviar
            </Button>
          )}
        </Group>
      </Box>
    </Box>
  );
};

export default PromptInput;

