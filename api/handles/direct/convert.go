package direct

import (
	"encoding/json"
	"fmt"
	"strings"

	q "github.com/qdrant/go-client/qdrant"
)

func convertQdrantValue(value *q.Value) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.GetKind().(type) {
	case *q.Value_StringValue:
		return v.StringValue
	case *q.Value_IntegerValue:
		return v.IntegerValue
	case *q.Value_DoubleValue:
		return v.DoubleValue
	case *q.Value_BoolValue:
		return v.BoolValue
	case *q.Value_ListValue:
		list := make([]interface{}, len(v.ListValue.GetValues()))
		for i, item := range v.ListValue.GetValues() {
			list[i] = convertQdrantValue(item)
		}
		return list
	case *q.Value_StructValue:
		structMap := make(map[string]interface{})
		for key, val := range v.StructValue.GetFields() {
			structMap[key] = convertQdrantValue(val)
		}
		return structMap
	default:
		return nil
	}
}

// formatPayloadAsText formata o payload como texto legível para o LLM
func (h *Handler) FormatPayloadAsText(payload map[string]interface{}) string {
	// Campos importantes para propriedades imobiliárias
	var builder strings.Builder

	// Tipo de imóvel
	if typeVal, ok := payload["type"].(string); ok && typeVal != "" {
		builder.WriteString(fmt.Sprintf("Tipo: %s\n", translatePropertyType(typeVal)))
	}

	// Localização
	if location, ok := payload["location"].(string); ok && location != "" {
		builder.WriteString(fmt.Sprintf("Localização: %s\n", location))
	}

	// Área
	if area, ok := payload["area_square_meters"]; ok {
		builder.WriteString(fmt.Sprintf("Área: %.0f m²\n", toFloat64(area)))
	}

	// Preço inicial
	if price, ok := payload["starting_price_amount"]; ok {
		currency := "BRL"
		if curr, ok := payload["starting_price_currency"].(string); ok && curr != "unknown" {
			currency = curr
		}
		builder.WriteString(fmt.Sprintf("Preço Inicial: %s %.2f\n", currency, toFloat64(price)))
	}

	// Último lance
	if bidValue, ok := payload["bid_0_value"]; ok {
		currency := "BRL"
		if curr, ok := payload["bid_0_currency"].(string); ok {
			currency = curr
		}
		builder.WriteString(fmt.Sprintf("Último Lance: %s %.2f\n", currency, toFloat64(bidValue)))
	}

	// Data do leilão
	if bidDate, ok := payload["bid_0_date"].(string); ok && bidDate != "" {
		builder.WriteString(fmt.Sprintf("Data do Leilão: %s\n", bidDate))
	}

	// Status de ocupação
	if occupancy, ok := payload["occupancy_status"].(string); ok && occupancy != "" {
		builder.WriteString(fmt.Sprintf("Status: %s\n", translateOccupancyStatus(occupancy)))
	}

	// Tipo de leilão
	if auction, ok := payload["auction"].(string); ok && auction != "" {
		builder.WriteString(fmt.Sprintf("Leilão: %s\n", translateAuctionType(auction)))
	}

	// Status de lances
	if biddingStatus, ok := payload["bidding_status"].(string); ok && biddingStatus != "" {
		builder.WriteString(fmt.Sprintf("Status de Lances: %s\n", translateBiddingStatus(biddingStatus)))
	}

	// Número de lances
	if bidsCount, ok := payload["bids_count"]; ok {
		builder.WriteString(fmt.Sprintf("Número de Lances: %.0f\n", toFloat64(bidsCount)))
	}

	// URL da fonte
	if sourceURL, ok := payload["source_url"].(string); ok && sourceURL != "" {
		builder.WriteString(fmt.Sprintf("Link: %s\n", sourceURL))
	}

	// Se não conseguimos extrair nada, serializar como JSON
	if builder.Len() == 0 {
		jsonBytes, err := json.Marshal(payload)
		if err == nil {
			return string(jsonBytes)
		}
	}

	return builder.String()
}

// toFloat64 converte interface{} para float64
func toFloat64(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		// Tentar parsear string como número
		var f float64
		fmt.Sscanf(v, "%f", &f)
		return f
	default:
		return 0
	}
}

// translatePropertyType traduz tipo de propriedade para português
func translatePropertyType(propType string) string {
	translations := map[string]string{
		"house":      "Casa",
		"apartment":  "Apartamento",
		"commercial": "Comercial",
		"land":       "Terreno",
		"farm":       "Fazenda",
	}
	if translated, ok := translations[propType]; ok {
		return translated
	}
	return propType
}

// translateOccupancyStatus traduz status de ocupação para português
func translateOccupancyStatus(status string) string {
	translations := map[string]string{
		"vacant":   "Desocupado",
		"occupied": "Ocupado",
		"unknown":  "Desconhecido",
	}
	if translated, ok := translations[status]; ok {
		return translated
	}
	return status
}

// translateAuctionType traduz tipo de leilão para português
func translateAuctionType(auctionType string) string {
	translations := map[string]string{
		"judicial":      "Judicial",
		"extrajudicial": "Extrajudicial",
	}
	if translated, ok := translations[auctionType]; ok {
		return translated
	}
	return auctionType
}

// translateBiddingStatus traduz status de lances para português
func translateBiddingStatus(status string) string {
	translations := map[string]string{
		"open":   "Aberto",
		"closed": "Encerrado",
	}
	if translated, ok := translations[status]; ok {
		return translated
	}
	return status
}
