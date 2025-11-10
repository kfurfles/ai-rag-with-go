import { useEffect, useRef } from "react";
import { Title, Button, Group, ScrollArea, Box, Text } from "@mantine/core";
import { IconPlus } from "@tabler/icons-react";
import { useWindowStore } from "./store/useWindowStore";
import TestWindow from "./components/TestWindow";
import PromptInput from "./components/PromptInput";

function App() {
  const { windows, addWindow } = useWindowStore();
  const initialized = useRef(false);

  // Inicializar com uma janela com URL padrão
  useEffect(() => {
    if (!initialized.current && windows.length === 0) {
      initialized.current = true;
      addWindow("http://localhost:4444/direct/json");
      addWindow("http://localhost:4444/direct/text");
      addWindow("http://localhost:4444/direct/html");
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return (
    <Box
      style={{
        minHeight: "100vh",
        backgroundColor: "#0f0e17",
        maxWidth: "initial",
        minWidth: "100vw",
        paddingBottom: "120px", // Espaço para o prompt fixo
      }}
    >
      <Box py="md">
        {/* Header */}
        <Box px="md" mb="md">
          <Group justify="space-between">
            <Box>
              <Title order={1} c="#fffffe">Prompt Validator</Title>
              <Text c="#a7a9be" size="sm">
                Teste e compare prompts em múltiplas janelas
              </Text>
            </Box>
            <Button 
              leftSection={<IconPlus size={16} />} 
              onClick={() => addWindow()}
              bg="#ff8906"
              c="#fffffe"
              styles={{ root: { '&:hover': { backgroundColor: '#e57805' } } }}
            >
              Adicionar Janela
            </Button>
          </Group>
        </Box>

        {/* Janelas de teste com scroll horizontal */}
        <ScrollArea type="auto">
          <Box px="xs">
            <Group align="flex-start" gap="sm" wrap="nowrap">
              {windows.map((window) => (
                <TestWindow key={window.id} windowId={window.id} />
              ))}
            </Group>
          </Box>
        </ScrollArea>

        {/* Info quando não há janelas */}
        {windows.length === 0 && (
          <Box ta="center" py="xl">
            <Text c="#a7a9be" size="lg" mb="md">
              Nenhuma janela de teste aberta
            </Text>
            <Button 
              leftSection={<IconPlus size={16} />} 
              onClick={() => addWindow()}
              bg="#ff8906"
              c="#fffffe"
              styles={{ root: { '&:hover': { backgroundColor: '#e57805' } } }}
            >
              Adicionar Primeira Janela
            </Button>
          </Box>
        )}
      </Box>

      {/* Prompt Input Fixo */}
      <PromptInput />
    </Box>
  );
}

export default App;
