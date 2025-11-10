import { Card, Stack, TextInput, Group, ActionIcon, Loader, Text } from '@mantine/core';
import { IconX } from '@tabler/icons-react';
import { useWindowStore } from '../store/useWindowStore';
import { RequestStatus } from '../types';
import ChatWindow from './ChatWindow';

interface TestWindowProps {
  windowId: string;
}

const TestWindow: React.FC<TestWindowProps> = ({ windowId }) => {
  const {
    windows,
    removeWindow,
    updateWindowTitle,
    updateWindowUrl,
  } = useWindowStore();

  const window = windows.find(w => w.id === windowId);

  if (!window) {
    return null;
  }

  const isLoading = window.status === RequestStatus.Loading;

  const handleTitleChange = (value: string) => {
    updateWindowTitle(windowId, value);
  };

  const handleUrlChange = (value: string) => {
    updateWindowUrl(windowId, value);
  };

  const handleRemove = () => {
    removeWindow(windowId);
  };

  return (
    <Card
      shadow="sm"
      padding="lg"
      radius="md"
      withBorder
      bg="#fffffe"
      style={{ 
        minWidth: 600, 
        flex: '1 1 0', 
        maxWidth: 'none',
        borderColor: '#2e2f3e'
      }}
    >
      <Stack gap="md">
        {/* Header */}
        <Group justify="space-between">
          <TextInput
            value={window.title}
            onChange={(e) => handleTitleChange(e.currentTarget.value)}
            variant="unstyled"
            size="lg"
            fw={700}
            c="#0f0e17"
            style={{ flex: 1 }}
            styles={{
              input: { color: '#0f0e17' }
            }}
          />
          <ActionIcon
            color="#e53170"
            variant="subtle"
            onClick={handleRemove}
            disabled={isLoading}
            styles={{
              root: { 
                color: '#e53170',
                '&:hover': { backgroundColor: '#e5317020' }
              }
            }}
          >
            <IconX size={18} />
          </ActionIcon>
        </Group>

        {/* URL */}
        <TextInput
          label="URL da API"
          placeholder="http://localhost:8000/api/chat"
          value={window.url}
          onChange={(e) => handleUrlChange(e.currentTarget.value)}
          disabled={isLoading}
          required
          styles={{
            label: { color: '#0f0e17', fontWeight: 600 },
            input: { 
              color: '#0f0e17',
              borderColor: '#a7a9be',
              '&::placeholder': { color: '#a7a9be' },
              '&:focus': { borderColor: '#ff8906' }
            }
          }}
        />

        {/* Status indicator */}
        {isLoading && (
          <Group>
            <Loader size="sm" color="#ff8906" />
            <Text size="sm" c="#a7a9be">Enviando requisição...</Text>
          </Group>
        )}

        {/* Chat Window */}
        <ChatWindow messages={window.messages} />
      </Stack>
    </Card>
  );
};

export default TestWindow;
