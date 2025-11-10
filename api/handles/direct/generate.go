package direct

import (
	"fmt"
	"strings"

	"github.com/kfurfles/hfa/package/log"
)

const systemPrompt = `Você é um assistente especializado em informações sobre propriedades de leilões.

INSTRUÇÕES IMPORTANTES:
- Use APENAS as informações do contexto fornecido abaixo.
- Se a informação não estiver no contexto, diga claramente que não tem essa informação.
- Responda SEMPRE em formato JSON **VÁLIDO**, seguindo o schema abaixo:
{
  "blocks": [
    {
      "type": "text",
      "content": string
    }
  ]
}
- CRÍTICO: Retorne JSON válido PRONTO PARA PARSE. 
- Dentro dos valores de string, use \n para quebras de linha (não quebras reais).
- Na estrutura do JSON, você pode usar quebras reais para formatação.
- NÃO inclua texto fora do JSON final.
- Utilize sintaxe Markdown dentro do conteúdo (negrito, links, tabelas, etc).
- Utilize o padrão visual com emojis conforme as instruções abaixo.
- Seja claro, objetivo e preciso.
- Formate valores monetários em BRL com separador de milhar e duas casas decimais.
- Mantenha um tom profissional e prestativo.`

// Generate constrói o contexto e gera a resposta estruturada da IA
func (h *Handler) Generate(query string, retrievedDocs []RetrievalResult) (string, error) {
	if len(retrievedDocs) == 0 {
		return `{"blocks":[{"type":"text","content":"Nenhum resultado encontrado no contexto."}]}`, nil
	}

	// Montagem do contexto
	contextParts := make([]string, 0, len(retrievedDocs))
	for i, doc := range retrievedDocs {
		contextParts = append(contextParts, fmt.Sprintf("--- Documento %d (Relevância: %.2f) ---\n%s\n", i+1, doc.Score, doc.Content))
	}
	contextStr := strings.Join(contextParts, "\n")

	// Prompt otimizado para BLOCO ÚNICO com TUDO
	userPrompt := fmt.Sprintf(`Com base SOMENTE nas informações abaixo, gere uma resposta estruturada no formato JSON compatível com a seguinte interface:
	
{
  "blocks": [
    {
      "type": "text",
      "content": string
    }
  ]
}

### 🎯 INSTRUÇÕES DE GERAÇÃO

1. **Bloco de Texto ÚNICO com TUDO (type: "text")**:
   - Consolide TODOS os imóveis E a tabela resumo em UM ÚNICO bloco de texto
   - Para cada imóvel, use o seguinte formato em Markdown:

   🏠 **{{Tipo}} — {{Bairro}}, {{Cidade}} ({{Estado}})**

   📍 Endereço: {{Endereço Completo}}
   📐 Área: {{Área}} m²
   💰 Preço Inicial: BRL {{Preço Inicial}}
   🔨 Último Lance: BRL {{Último Lance}}
   📅 Data do Leilão: {{Data formatada}}
   ⚖️ Tipo de Leilão: {{Leilão}}
   📊 Status de Lances: {{Status de Lances}}
   👥 Número de Lances: {{Número de Lances}}
   🏡 Ocupação: {{Status (se houver)}}

   [🔗 Ver detalhes do imóvel]({{Link}})

   ---

   - Após listar todos os imóveis, adicione um separador e a tabela resumo:

   ---

   ## 📊 Resumo dos Imóveis

   | 📍 Localização | Tipo | Área (m²) | 💰 Último Lance (BRL) | 🗓️ Data Leilão | ⚖️ Tipo | 🏷️ Status | 🔗 Link |
   |---|---|---|---|---|---|---|---|
   | {{Bairro}} | {{Tipo}} | {{Área}} | {{Último Lance}} | {{Data}} | {{Leilão}} | {{Status}} | [Ver]({{Link}}) |
   ...

2. **Regras Importantes**:
   - Gere APENAS 1 bloco do tipo "text" contendo TUDO
   - Use \\n para quebras de linha dentro do conteúdo
   - Use --- para separar cada imóvel visualmente
   - Integre os links usando sintaxe Markdown: [texto do link](url)
   - Integre a tabela usando sintaxe Markdown (GitHub Flavored Markdown)
   - NÃO crie múltiplos blocos
   - NÃO crie blocos "link" ou "table" separados
   - NÃO crie blocos "image" separados (se necessário, use sintaxe markdown: ![alt](url))

3. Se o contexto não contiver informações válidas, retorne:
   {"blocks":[{"type":"text","content":"Nenhum resultado encontrado no contexto."}]}

---

## EXEMPLO DE OUTPUT ESPERADO

{
  "blocks": [
    {
      "type": "text",
      "content": "🏠 **Casa — Vila Campestre, São Paulo (SP)**\\n\\n📍 Endereço: Rua Mendes Nunes, 451\\n📐 Área: 130 m²\\n💰 Preço Inicial: BRL 212,934.02\\n🔨 Último Lance: BRL 425,868.04\\n📅 Data do Leilão: 20/10/2025\\n⚖️ Tipo de Leilão: Judicial\\n📊 Status de Lances: Aberto\\n👥 Número de Lances: 2\\n🏡 Ocupação: Desconhecido\\n\\n[🔗 Ver detalhes do imóvel](https://www.megaleiloes.com.br/imoveis/casas/sp/sao-paulo/parte-ideal-de-casa-130-m2-vila-campestre-sao-paulo-sp-j115772)\\n\\n---\\n\\n🏠 **Casa — Jardim Residencial Esmeralda, Ouroeste (SP)**\\n\\n📍 Endereço: Rua Paschoal Paes de Araújo, 482\\n📐 Área: 199 m²\\n💰 Preço Inicial: BRL 285,967.08\\n🔨 Último Lance: BRL 285,967.08\\n📅 Data do Leilão: 10/11/2025\\n⚖️ Tipo de Leilão: Judicial\\n📊 Status de Lances: waiting\\n👥 Número de Lances: 2\\n🏡 Ocupação: Desconhecido\\n\\n[🔗 Ver detalhes do imóvel](https://www.megaleiloes.com.br/imoveis/casas/sp/ouroeste/casa-199-m2-jardim-residencial-esmeralda-ouroeste-sp-j123456)\\n\\n---\\n\\n🏠 **Casa — Jardim Buriti, Buritama (SP)**\\n\\n📍 Endereço: Avenida Galdino Alves de Souza Pereira, 863\\n📐 Área: 124 m²\\n💰 Preço Inicial: BRL 518,275.79\\n🔨 Último Lance: BRL 518,275.79\\n📅 Data do Leilão: 05/11/2025\\n⚖️ Tipo de Leilão: Extrajudicial\\n📊 Status de Lances: Aberto\\n👥 Número de Lances: 2\\n🏡 Ocupação: Desconhecido\\n\\n[🔗 Ver detalhes do imóvel](https://www.megaleiloes.com.br/imoveis/casas/sp/buritama/casa-124-m2-jardim-buriti-buritama-sp-e789012)\\n\\n---\\n\\n## 📊 Resumo dos Imóveis\\n\\n| 📍 Localização | Tipo | Área (m²) | 💰 Último Lance (BRL) | 🗓️ Data Leilão | ⚖️ Tipo | 🏷️ Status | 🔗 Link |\\n|---|---|---|---|---|---|---|---|\\n| Vila Campestre | Casa | 130 | 425,868.04 | 20/10/2025 | Judicial | Aberto | [Ver](https://www.megaleiloes.com.br/imoveis/casas/sp/sao-paulo/parte-ideal-de-casa-130-m2-vila-campestre-sao-paulo-sp-j115772) |\\n| Jardim Residencial Esmeralda | Casa | 199 | 285,967.08 | 10/11/2025 | Judicial | waiting | [Ver](https://www.megaleiloes.com.br/imoveis/casas/sp/ouroeste/casa-199-m2-jardim-residencial-esmeralda-ouroeste-sp-j123456) |\\n| Jardim Buriti | Casa | 124 | 518,275.79 | 05/11/2025 | Extrajudicial | Aberto | [Ver](https://www.megaleiloes.com.br/imoveis/casas/sp/buritama/casa-124-m2-jardim-buriti-buritama-sp-e789012) |"
    }
  ]
}

---

## CONTEXTO
%s

## PERGUNTA
%s
`, contextStr, query)

	response, err := h.Rag.SynthezeClient.Call(systemPrompt, userPrompt)
	if err != nil {
		log.Error("Failed to generate response: %v", err)
		return "", fmt.Errorf("failed to generate response: %w", err)
	}

	log.Info("Response generated successfully", nil)
	return response, nil
}
