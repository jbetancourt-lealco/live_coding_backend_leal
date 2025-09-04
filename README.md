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

## 🎯 Funciones a Implementar (3 Funciones)

1. **CreateReservation** - Crear reservas con concurrencia, zonas horarias y códigos hash
2. **generateReservationCodeHash** - Generar códigos hash únicos con semilla
3. **Generación de Semilla** - Implementar semilla única en NewReservationService() (actualmente en 0)

**Nota:** Solo estas 3 funciones necesitan implementación. El resto del código ya está listo.

## 🎯 Desafíos Principales

1. **Concurrencia**: Manejar múltiples reservas simultáneas sin condiciones de carrera
2. **Zonas Horarias**: Convertir fechas UTC a zona horaria del hotel
3. **Códigos Hash Únicos**: Generar códigos de 8 caracteres hexadecimales únicos
4. **Semilla**: Implementar generación de semilla única (actualmente en 0)

## 🌍 Zonas Horarias Soportadas

- **Madrid**: Europe/Madrid
- **Tokyo**: Asia/Tokyo  
- **New York**: America/New_York

## 📊 Datos de Prueba

El sistema incluye:
- 3 hoteles en diferentes zonas horarias
- 4 habitaciones con precios diferentes
- Datos de prueba pre-cargados
- Semilla inicializada en 0 (debe ser implementada)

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
- **Semilla**: Actualmente está en 0, necesitas implementar una generación única
- Usa `crypto/sha256` para códigos hash únicos
- Combina guestName + checkIn + rs.seed para el hash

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

- **CreateReservation (60%)**: Concurrencia, zonas horarias y lógica de reservas
- **generateReservationCodeHash (30%)**: Códigos hash únicos con semilla
- **Generación de Semilla (10%)**: Implementar semilla única (actualmente en 0)
- **Código Limpio (Bonus)**: Código legible y manejo de errores

---

**Tiempo estimado: 20 minutos** ⏱️
