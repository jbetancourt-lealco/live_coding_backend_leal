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
├── .gitignore                # Archivos a ignorar en Git
└── README.md                 # Este archivo
```

## 🧪 Casos de Prueba

Para ejecutar los casos de prueba, descomenta las líneas en `main.go`:

```go
// Descomenta estas líneas en main() para ejecutar tests
testCases := NewTestCases(service)
testCases.RunAllTests(ctx)
```

O ejecuta directamente:
```bash
go run main.go test_cases.go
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
- Convierte fechas a zona horaria del hotel con `time.LoadLocation()`
- Maneja errores de concurrencia apropiadamente
- Verifica conflictos de fechas antes de crear reservas

## 📚 Cómo Usar Este Repositorio

### Para Evaluadores:
1. Clona el repositorio
2. Entrega `main.go` y `test_cases.go` al candidato
3. Proporciona las instrucciones en `INSTRUCCIONES_PRUEBA_TECNICA.md`
4. Evalúa la implementación según los criterios establecidos

### Para Candidatos:
1. Lee las instrucciones detalladas en `INSTRUCCIONES_PRUEBA_TECNICA.md`
2. Implementa las funciones marcadas con `TODO`
3. Ejecuta los casos de prueba para validar tu implementación
4. Enfócate en concurrencia y manejo de zonas horarias

## 🎯 Criterios de Evaluación

- **Funcionalidad (40%)**: Implementación correcta de todas las funciones
- **Concurrencia (30%)**: Uso correcto de mutexes y prevención de condiciones de carrera
- **Zonas Horarias (20%)**: Conversión correcta de fechas y cálculos
- **Código Limpio (10%)**: Código legible y manejo de errores

---

**Tiempo estimado: 20 minutos** ⏱️
