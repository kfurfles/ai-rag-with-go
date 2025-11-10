import { Box, Code, Image, Anchor, Text } from "@mantine/core";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import remarkBreaks from "remark-breaks";
import type { APIBlock } from "../types";

interface ResponseDisplayProps {
  blocks: APIBlock[];
}

const ResponseDisplay: React.FC<ResponseDisplayProps> = ({ blocks }) => {
  const renderBlock = (block: APIBlock, index: number) => {
    switch (block.type) {
      case "text": {
        // Processar quebras de linha: adicionar dois espaços antes de \n para hard break no markdown
        const processedContent = (block.content || "").replace(/\n/g, "  \n");
        return (
          <Box key={index} my="xs">
            <ReactMarkdown
              remarkPlugins={[remarkGfm, remarkBreaks]}
              components={{
                p: ({ children }) => (
                  <Text style={{ marginBottom: "8px" }}>{children}</Text>
                ),
                strong: ({ children }) => (
                  <Text span fw={700}>
                    {children}
                  </Text>
                ),
                em: ({ children }) => (
                  <Text span fs="italic">
                    {children}
                  </Text>
                ),
                a: ({ href, children }) => (
                  <Anchor href={href} target="_blank" rel="noopener noreferrer">
                    {children}
                  </Anchor>
                ),
                br: () => <br />,
              }}
            >
              {processedContent}
            </ReactMarkdown>
          </Box>
        );
      }

      case "code":
        return (
          <Box key={index} my="sm">
            <Code block>{block.content}</Code>
          </Box>
        );

      case "image":
        return (
          <Box key={index} my="sm">
            <Image
              src={block.url}
              alt={block.alt || "Image"}
              fit="contain"
              radius="md"
              style={{ maxWidth: "100%" }}
            />
          </Box>
        );

      case "link":
        return (
          <Box key={index} my="xs">
            <Anchor href={block.href} target="_blank" rel="noopener noreferrer">
              {block.content || block.href}
            </Anchor>
          </Box>
        );

      case "table":
        // Renderizar tabela markdown usando react-markdown com suporte a GFM
        return (
          <Box key={index} my="sm" style={{ overflowX: "auto" }}>
            <ReactMarkdown
              remarkPlugins={[remarkGfm]}
              components={{
                table: ({ children }) => (
                  <table
                    style={{
                      borderCollapse: "collapse",
                      width: "100%",
                      fontSize: "14px",
                    }}
                  >
                    {children}
                  </table>
                ),
                thead: ({ children }) => (
                  <thead style={{ backgroundColor: "#f8f9fa" }}>
                    {children}
                  </thead>
                ),
                tbody: ({ children }) => <tbody>{children}</tbody>,
                tr: ({ children }) => (
                  <tr style={{ borderBottom: "1px solid #dee2e6" }}>
                    {children}
                  </tr>
                ),
                th: ({ children }) => (
                  <th
                    style={{
                      padding: "12px",
                      textAlign: "left",
                      fontWeight: 600,
                      borderBottom: "2px solid #dee2e6",
                    }}
                  >
                    {children}
                  </th>
                ),
                td: ({ children }) => (
                  <td style={{ padding: "12px", textAlign: "left" }}>
                    {children}
                  </td>
                ),
              }}
            >
              {block.content || ""}
            </ReactMarkdown>
          </Box>
        );

      default:
        return (
          <Text key={index} c="dimmed">
            Tipo de bloco desconhecido: {block.type}
          </Text>
        );
    }
  };

  return <Box>{blocks.map((block, index) => renderBlock(block, index))}</Box>;
};

export default ResponseDisplay;
