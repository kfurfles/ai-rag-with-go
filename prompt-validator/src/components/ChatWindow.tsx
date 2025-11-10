import { Box, ScrollArea, Stack, Paper, Text, Group, ActionIcon, CopyButton, Tooltip } from '@mantine/core';
import { IconCopy, IconCheck } from '@tabler/icons-react';
import type { ChatMessage, APIBlock } from '../types';
import ResponseDisplay from './ResponseDisplay';

interface ChatWindowProps {
  messages: ChatMessage[];
}

const ChatWindow: React.FC<ChatWindowProps> = ({ messages }) => {
  const renderMessageContent = (message: ChatMessage) => {
    // Se o conteúdo é um array de blocos (resposta da API)
    if (Array.isArray(message.content)) {
      return <ResponseDisplay blocks={message.content as APIBlock[]} />;
    }
    
    // Se o conteúdo é string simples
    if (typeof message.content === 'string') {
      return <Text style={{ whiteSpace: 'pre-wrap' }}>{message.content}</Text>;
    }
    
    // Se o conteúdo é um ReactNode
    return <>{message.content}</>;
  };

  const getMessageCopyText = (message: ChatMessage): string => {
    if (Array.isArray(message.content)) {
      // Extrair texto dos blocos
      return (message.content as APIBlock[])
        .map(block => block.content || '')
        .join('\n\n');
    }
    
    if (typeof message.content === 'string') {
      return message.content;
    }
    
    return '';
  };

  return (
    <ScrollArea style={{ height: 'calc(100vh - 380px)' }} type="auto">
      <Stack gap="md" p="md">
        {messages.length === 0 ? (
          <Text c="#a7a9be" ta="center">
            Nenhuma mensagem ainda. Envie um prompt para começar.
          </Text>
        ) : (
          messages.map((message) => (
            <Paper
              key={message.id}
              p="md"
              radius="md"
              withBorder
              bg={
                message.role === 'user' 
                  ? '#ff890610' 
                  : message.role === 'assistant' 
                    ? '#f8f8f8' 
                    : '#e5317010'
              }
              style={{
                borderColor: message.role === 'user' 
                  ? '#ff890630' 
                  : message.role === 'assistant' 
                    ? '#e5e5e5' 
                    : '#e5317030'
              }}
            >
              <Group justify="space-between" mb="xs">
                <Text fw={600} size="sm" c={message.role === 'system' ? '#e53170' : '#0f0e17'}>
                  {message.role === 'user' ? 'Você' : message.role === 'assistant' ? 'Assistente' : 'Sistema'}
                </Text>
                
                {message.role === 'assistant' && (
                  <CopyButton value={getMessageCopyText(message)} timeout={2000}>
                    {({ copied, copy }) => (
                      <Tooltip label={copied ? 'Copiado!' : 'Copiar resposta'}>
                        <ActionIcon 
                          color={copied ? '#ff8906' : '#a7a9be'} 
                          variant="subtle" 
                          onClick={copy}
                          styles={{
                            root: {
                              color: copied ? '#ff8906' : '#a7a9be',
                              '&:hover': { backgroundColor: copied ? '#ff890620' : '#a7a9be20' }
                            }
                          }}
                        >
                          {copied ? <IconCheck size={16} /> : <IconCopy size={16} />}
                        </ActionIcon>
                      </Tooltip>
                    )}
                  </CopyButton>
                )}
              </Group>
              
              <Box>
                {renderMessageContent(message)}
              </Box>
              
              <Text size="xs" c="#a7a9be" mt="xs">
                {message.timestamp.toLocaleTimeString()}
              </Text>
            </Paper>
          ))
        )}
      </Stack>
    </ScrollArea>
  );
};

export default ChatWindow;

