// Copyright 2025 The Go MCP SDK Authors. All rights reserved.   // Encabezado legal habitual.
// Use of this source code is governed by an MIT-style              // Indica licencia MIT.
// license that can be found in the LICENSE file.

//                                                          // Comentario de bloque vacío para separar.

// El programa demuestra cliente/servidor MCP sobre HTTP usando transporte "streamable".  // Descripción general.

package main // Define el paquete principal (ejecutable).

import ( // Importa dependencias estándar y el SDK MCP.
	"context"  // Contextos para cancelación y deadlines.
	"flag"     // Flags/argumentos de CLI.
	"fmt"      // Formateo y salida.
	"log"      // Logging.
	"net/http" // Servidor HTTP estándar.
	"os"       // Interacción con el sistema operativo (args, exit).
	"time"     // Fechas y zonas horarias.

	"github.com/modelcontextprotocol/go-sdk/mcp" // SDK de Go para MCP.
)

var ( // Define flags de línea de comandos con valores por defecto.
	host  = flag.String("host", "localhost", "host to connect to/listen on")                         // -host (cliente y servidor).
	port  = flag.Int("port", 8000, "port number to connect to/listen on")                            // -port (cliente y servidor).
	proto = flag.String("proto", "http", "if set, use as proto:// part of URL (ignored for server)") // -proto (solo cliente).
)

func main() { // Punto de entrada del programa.
	out := flag.CommandLine.Output() // Obtiene el writer donde se imprime la ayuda.
	flag.Usage = func() {            // Sobrescribe el handler de uso/ayuda.
		fmt.Fprintf(out, "Usage: %s <client|server> [-proto <http|https>] [-port <port] [-host <host>]\n\n", os.Args[0]) // Muestra sintaxis.
		fmt.Fprintf(out, "This program demonstrates MCP over HTTP using the streamable transport.\n")                    // Descripción.
		fmt.Fprintf(out, "It can run as either a server or client.\n\n")                                                 // Explica modos.
		fmt.Fprintf(out, "Options:\n")                                                                                   // Sección opciones.
		flag.PrintDefaults()                                                                                             // Imprime flags definidos arriba.
		fmt.Fprintf(out, "\nExamples:\n")                                                                                // Ejemplos de uso.
		fmt.Fprintf(out, "  Run as server:  %s server\n", os.Args[0])                                                    // Ejemplo servidor.
		fmt.Fprintf(out, "  Run as client:  %s client\n", os.Args[0])                                                    // Ejemplo cliente.
		fmt.Fprintf(out, "  Custom host/port: %s -port 9000 -host 0.0.0.0 server\n", os.Args[0])                         // Ejemplo host/puerto custom.
		os.Exit(1)                                                                                                       // Termina después de mostrar ayuda.
	}
	flag.Parse() // Parsea los flags y argumentos posicionales.

	if flag.NArg() != 1 { // Verifica que haya exactamente 1 argumento: client|server.
		fmt.Fprintf(out, "Error: Must specify 'client' or 'server' as first argument\n") // Mensaje de error.
		flag.Usage()                                                                     // Llama a la ayuda (sale con código 1 por el os.Exit).
	}
	mode := flag.Arg(0) // Toma el modo: "client" o "server".

	switch mode { // Selecciona comportamiento según el modo.
	case "server": // Modo servidor.
		if *proto != "http" { // Valida que proto sea http (servidor ignora -proto).
			log.Fatalf("Server only works with 'http' (you passed proto=%s)", *proto) // Aborta si se pasó https u otro.
		}
		runServer(fmt.Sprintf("%s:%d", *host, *port)) // Ejecuta servidor en "host:port".
	case "client": // Modo cliente.
		runClient(fmt.Sprintf("%s://%s:%d", *proto, *host, *port)) // Ejecuta cliente apuntando a "proto://host:port".
	default: // Modo inválido.
		fmt.Fprintf(os.Stderr, "Error: Invalid mode '%s'. Must be 'client' or 'server'\n\n", mode) // Error.
		flag.Usage()                                                                               // Muestra ayuda y sale.
	}
}

// GetTimeParams defines the parameters for the cityTime tool.    // Comentario: describe los parámetros del tool.
type GetTimeParams struct {
	City string `json:"city" jsonschema:"City to get time for (nyc, sf, or boston)"` // Campo esperado por el tool (con tags JSON y schema).
}

// getTime implements the tool that returns the current time for a given city. // Comentario descriptivo.
func getTime(ctx context.Context, req *mcp.CallToolRequest, params *GetTimeParams) (*mcp.CallToolResult, any, error) {
	// Define time zones for each city
	locations := map[string]string{ // Mapa de alias de ciudad → nombre de zona horaria IANA.
		"nyc":    "America/New_York",    // NYC = costa este.
		"sf":     "America/Los_Angeles", // SF = costa oeste.
		"boston": "America/New_York",    // Boston = costa este.
	}

	city := params.City // Lee la ciudad de los parámetros parseados por MCP.
	if city == "" {     // Si no se envió ciudad,
		city = "nyc" // Default to NYC                        // usa "nyc" como valor por defecto.
	}

	// Get the timezone.
	tzName, ok := locations[city] // Busca el nombre de zona horaria para la ciudad.
	if !ok {                      // Si no existe en el mapa,
		return nil, nil, fmt.Errorf("unknown city: %s", city) // devuelve error (MCP lo convierte en fallo del tool).
	}

	// Load the location.
	loc, err := time.LoadLocation(tzName) // Carga la ubicación de zona horaria.
	if err != nil {                       // Maneja posibles errores de carga.
		return nil, nil, fmt.Errorf("failed to load timezone: %w", err)
	}

	// Get current time in that location.
	now := time.Now().In(loc) // Obtiene la hora actual en esa zona.

	// Format the response.
	cityNames := map[string]string{ // Mapa para imprimir nombres “bonitos”.
		"nyc":    "New York City",
		"sf":     "San Francisco",
		"boston": "Boston",
	}

	response := fmt.Sprintf("The current time in %s is %s", // Construye la cadena de respuesta para el usuario/LLM.
		cityNames[city],
		now.Format(time.RFC3339)) // Formato ISO 8601 (RFC3339).

	return &mcp.CallToolResult{ // Devuelve el resultado del tool en formato MCP.
		Content: []mcp.Content{ // Lista de contenidos (puede haber varios tipos).
			&mcp.TextContent{Text: response}, // Aquí: contenido de texto con la respuesta.
		},
	}, nil, nil // Segundo valor (any) no se usa; error nil indica éxito.
}

func runServer(url string) { // Arranca un servidor MCP en la dirección dada.
	// Create an MCP server.
	server := mcp.NewServer(&mcp.Implementation{ // Crea instancia de servidor MCP con metadatos.
		Name:    "time-server", // Nombre del servidor.
		Version: "1.0.0",       // Versión.
	}, nil) // Opciones adicionales (nil = por defecto).

	// Add the cityTime tool.
	mcp.AddTool(server, &mcp.Tool{ // Registra un tool disponible en el servidor.
		Name:        "cityTime",                                              // Nombre del tool (para invocarlo).
		Description: "Get the current time in NYC, San Francisco, or Boston", // Descripción (aparece en ListTools).
	}, getTime) // Función Go que implementa la lógica del tool.

	// Create the streamable HTTP handler.
	handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server { // Crea un handler HTTP “streamable”.
		return server // Devuelve el mismo server para cualquier request entrante.
	}, nil) // Opciones del handler (nil = por defecto).

	handlerWithLogging := loggingHandler(handler) // Envuelve el handler con logging HTTP (¡OJO! falta su implementación).

	log.Printf("MCP server listening on %s", url)                    // Log inicial: dirección donde escucha.
	log.Printf("Available tool: cityTime (cities: nyc, sf, boston)") // Log: tool disponible.

	// Start the HTTP server with logging handler.
	if err := http.ListenAndServe(url, handlerWithLogging); err != nil { // Inicia servidor HTTP con el handler.
		log.Fatalf("Server failed: %v", err) // Aborta si falla.
	}
}

func runClient(url string) { // Ejecuta el flujo de cliente MCP contra la URL dada.
	ctx := context.Background() // Contexto base sin deadline/cancelación.

	// Create the URL for the server.
	log.Printf("Connecting to MCP server at %s", url) // Log de conexión.

	// Create an MCP client.
	client := mcp.NewClient(&mcp.Implementation{ // Crea cliente MCP con metadatos.
		Name:    "time-client", // Nombre del cliente.
		Version: "1.0.0",       // Versión.
	}, nil) // Opciones (nil = por defecto).

	// Connect to the server.
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: url}, nil) // Abre sesión MCP usando transporte streamable a la URL.
	if err != nil {                                                                         // Manejo de error de conexión.
		log.Fatalf("Failed to connect: %v", err) // Aborta si no puede conectar.
	}
	defer session.Close() // Asegura cerrar la sesión al salir.

	log.Printf("Connected to server (session ID: %s)", session.ID()) // Log: ID de sesión (útil para depuración).

	// First, list available tools.
	log.Println("Listing available tools...")       // Log: comienza ListTools.
	toolsResult, err := session.ListTools(ctx, nil) // Solicita al servidor la lista de tools disponibles.
	if err != nil {                                 // Maneja error de ListTools.
		log.Fatalf("Failed to list tools: %v", err) // Aborta si falla.
	}

	for _, tool := range toolsResult.Tools { // Itera tools devueltos.
		log.Printf("  - %s: %s\n", tool.Name, tool.Description) // Imprime nombre y descripción.
	}

	// Call the cityTime tool for each city.
	cities := []string{"nyc", "sf", "boston"} // Lista de ciudades a consultar.

	log.Println("Getting time for each city...") // Log informativo.
	for _, city := range cities {                // Itera sobre cada ciudad.
		// Call the tool.
		result, err := session.CallTool(ctx, &mcp.CallToolParams{ // Llama al tool por nombre con argumentos.
			Name: "cityTime", // Nombre del tool registrado en el server.
			Arguments: map[string]any{ // Argumentos (MCP serializa a JSON).
				"city": city, // city = "nyc" | "sf" | "boston".
			},
		})
		if err != nil { // Maneja error de invocación.
			log.Printf("Failed to get time for %s: %v\n", city, err) // Log de error por ciudad.
			continue                                                 // Continúa con la siguiente ciudad.
		}

		// Print the result.
		for _, content := range result.Content { // Recorre contenidos devueltos por el tool.
			if textContent, ok := content.(*mcp.TextContent); ok { // Si es contenido de texto,
				log.Printf("  %s", textContent.Text) // imprime el texto.
			}
		}
	}

	log.Println("Client completed successfully") // Log final del cliente.
}

func loggingHandler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL)
		h.ServeHTTP(w, r)
	})
}
