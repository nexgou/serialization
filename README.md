# Serialization Module

Encode and decode data in JSON and XML formats. Provides both compact and pretty-print variants.

## When to use

Use `SerializationModule` to:

- Encode structs to JSON/XML byte slices for storage, messaging, or responses
- Decode JSON/XML payloads from external services into Go structs
- Switch between formats dynamically based on `Accept` headers or config

## Configuration

No environment variables required.

## API Reference

### `SerializationService`

| Method | Signature | Description |
|--------|-----------|-------------|
| `EncodeJSON` | `(v any) ([]byte, error)` | Compact JSON encoding |
| `EncodeJSONPretty` | `(v any) ([]byte, error)` | Indented JSON encoding |
| `DecodeJSON` | `(data []byte, target any) error` | Decode JSON into target |
| `EncodeXML` | `(v any) ([]byte, error)` | Compact XML encoding |
| `EncodeXMLPretty` | `(v any) ([]byte, error)` | Indented XML with XML header |
| `DecodeXML` | `(data []byte, target any) error` | Decode XML into target |
| `Encode` | `(format Format, v any) ([]byte, error)` | Format-agnostic encoding |
| `Decode` | `(format Format, data []byte, target any) error` | Format-agnostic decoding |

### `Format` constants

```go
const (
    FormatJSON Format = "json"
    FormatXML  Format = "xml"
)
```

## Practical Usage

### 1. Encode to JSON for a message queue

```go
func (s *OrderService) PublishOrder(order Order) error {
    data, err := s.serializer.EncodeJSON(order)
    if err != nil {
        return err
    }
    return s.queue.Publish(ctx, "orders", data)
}
```

### 2. Decode an incoming event payload

```go
func (s *OrderService) HandleOrderEvent(msg nexgou.QueueMessage) {
    var order Order
    if err := s.serializer.DecodeJSON(msg.Payload, &order); err != nil {
        s.log.Error("bad payload", "err", err)
        return
    }
    s.processOrder(order)
}
```

### 3. Return XML based on Accept header

```go
func (c *ProductController) GetProduct(ctx *nexgou.Context) error {
    product, _ := c.products.FindByID(ctx.Param("id"))

    if ctx.Header("Accept") == "application/xml" {
        data, _ := c.serializer.EncodeXMLPretty(product)
        ctx.Writer.Header().Set("Content-Type", "application/xml")
        ctx.Writer.Write(data)
        return nil
    }
    return ctx.JSON(200, product)
}
```

### 4. Format-agnostic pipeline

```go
format := nexgou.FormatJSON // or FormatXML from config
data, _ := c.serializer.Encode(format, payload)
```

### 5. Module wiring

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports:   []nexgou.IModule{nexgou.LogModule, nexgou.SerializationModule},
    Providers: []any{NewOrderService},
})
```

---

# Módulo Serialization

Codificación y decodificación JSON y XML con soporte para formato legible (pretty-print).

## Cuándo usarlo

Usa `SerializationModule` cuando necesites:

- Serializar structs a JSON/XML para respuestas de API o archivos
- Deserializar cuerpos de peticiones o archivos de configuración
- Formatear JSON/XML con indentación para logs o exportaciones

## Configuración

No requiere variables de entorno.

## Referencia de API

### `SerializationService`

| Método | Firma | Descripción |
|--------|-------|-------------|
| `EncodeJSON` | `(v any) ([]byte, error)` | Serializa a JSON compacto |
| `EncodeJSONPretty` | `(v any) ([]byte, error)` | Serializa a JSON con indentación |
| `DecodeJSON` | `(data []byte, v any) error` | Deserializa desde JSON |
| `EncodeXML` | `(v any) ([]byte, error)` | Serializa a XML compacto |
| `EncodeXMLPretty` | `(v any) ([]byte, error)` | Serializa a XML con indentación |
| `DecodeXML` | `(data []byte, v any) error` | Deserializa desde XML |

## Uso práctico

### 1. Serializar a JSON

```go
type Product struct {
    ID    int     `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
}

data, err := s.serializer.EncodeJSON(Product{ID: 1, Name: "Widget", Price: 9.99})
// data = {"id":1,"name":"Widget","price":9.99}
```

### 2. JSON con formato legible

```go
data, err := s.serializer.EncodeJSONPretty(product)
// data =
// {
//   "id": 1,
//   "name": "Widget",
//   "price": 9.99
// }
```

### 3. Deserializar JSON

```go
var product Product
err := s.serializer.DecodeJSON(data, &product)
```

### 4. Serializar a XML

```go
type Order struct {
    XMLName xml.Name `xml:"order"`
    ID      int      `xml:"id"`
    Total   float64  `xml:"total"`
}

data, err := s.serializer.EncodeXML(Order{ID: 42, Total: 99.50})
// data = <order><id>42</id><total>99.5</total></order>
```

### 5. Serialización en un handler HTTP

```go
func (c *ExportController) ExportJSON(ctx *nexgou.Context) {
    orders, _ := c.service.GetAll(ctx.Request.Context())
    data, err := c.serializer.EncodeJSONPretty(orders)
    if err != nil {
        ctx.JSON(500, map[string]string{"error": "error de serialización"})
        return
    }
    ctx.Writer.Header().Set("Content-Type", "application/json")
    ctx.Writer.Write(data)
}
```

### 6. Configuración de módulo

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.LogModule,
        nexgou.SerializationModule,
    },
    Providers: []any{NewExportController},
})
```
