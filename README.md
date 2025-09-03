# 🏨 Prueba Técnica - Sistema de Reservas de Hotel

## 🎯 Descripción
Sistema de reservas de hotel que maneja concurrencia transaccional y múltiples zonas horarias.

## 🚀 Configuración Rápida

### Sin Base de Datos (Recomendado)
```bash
# Instalar dependencias
go mod tidy

# Ejecutar la aplicación
go run main.go
```

### Con Casos de Prueba
```bash
# Ejecutar casos de prueba
go run main.go test_cases.go
```

## 📋 Estructura del Proyecto

```
├── main.go                    # Código base con estructura
├── test_cases.go             # Casos de prueba
├── INSTRUCCIONES_PRUEBA_TECNICA.md  # Instrucciones detalladas
├── SOLUCION_EJEMPLO.md       # Ejemplo de implementación
└── README.md                 # Este archivo
```

## 🧪 Casos de Prueba

Para ejecutar los casos de prueba, descomenta las líneas en `main.go`:

```go
// Descomenta estas líneas en main() para ejecutar tests
testCases := NewTestCases(service)
testCases.RunAllTests(ctx)
```

## 🎯 Funciones a Implementar

1. **CreateReservation** - Crear reservas con concurrencia
2. **GetReservationsByDateRange** - Consultar reservas por fechas
3. **CancelReservation** - Cancelar reservas con reglas de negocio
4. **GetHotelTimezone** - Obtener zona horaria del hotel

## 🌍 Zonas Horarias Soportadas

- **Madrid**: Europe/Madrid
- **Tokyo**: Asia/Tokyo  
- **New York**: America/New_York

## 📊 Datos de Prueba

El sistema incluye:
- 3 hoteles en diferentes zonas horarias
- 4 habitaciones con precios diferentes
- Datos de prueba pre-cargados

## 🔧 Dependencias

- Go 1.23+
- Solo dependencias estándar de Go (sin base de datos externa)

## 💡 Pistas de Implementación

- Usa `sync.RWMutex` para evitar condiciones de carrera
- Implementa `Lock()` para operaciones de escritura críticas
- Implementa `RLock()` para operaciones de lectura concurrente
- Convierte fechas a zona horaria del hotel
- Maneja errores de concurrencia apropiadamente

---

**Tiempo estimado: 20 minutos** ⏱️
