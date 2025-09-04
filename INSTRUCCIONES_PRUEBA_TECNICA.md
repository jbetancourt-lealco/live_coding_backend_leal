# Prueba Técnica - Desarrollador Backend Senior

## 🎯 Objetivo
Implementar un sistema de reservas de hotel que maneje concurrencia transaccional y diferentes zonas horarias.

## ⏱️ Tiempo Estimado
**20 minutos máximo**

## 📋 Contexto
Eres el desarrollador backend de un sistema de reservas de hoteles internacionales. El sistema debe manejar reservas concurrentes de manera segura y considerar las zonas horarias de cada hotel para cálculos precisos.

## 🏗️ Estructura del Proyecto
- `main.go`: Código base con estructura y datos de prueba en memoria
- `test_cases.go`: Casos de prueba automatizados
- Datos en memoria: Hoteles en Madrid, Tokyo y New York
- Hoteles con diferentes zonas horarias: Europe/Madrid, Asia/Tokyo, America/New_York

## 🎯 Tareas a Implementar (3 Funciones)

### 1. **CreateReservation** (15 minutos) - CONCURRENCIA + ZONAS HORARIAS + CÓDIGOS HASH
Implementar la lógica de creación de reservas con:
- ✅ Validación de existencia de habitación
- ✅ Verificación de conflictos de fechas (concurrencia)
- ✅ Cálculo de precio total considerando zona horaria del hotel
- ✅ Generación de código hash único con semilla
- ✅ Operación atómica con mutex para evitar condiciones de carrera
- ✅ Manejo apropiado de errores de concurrencia

**Reglas de negocio:**
- No se pueden hacer reservas superpuestas para la misma habitación
- El precio se calcula por noche en la zona horaria del hotel
- Las fechas de check-in/check-out deben estar en la zona horaria del hotel
- Cada reserva debe tener un código hash único de 8 caracteres hexadecimales
- Usar `rs.mutex.Lock()` para operaciones críticas

### 2. **generateReservationCodeHash** (5 minutos) - CÓDIGOS HASH CON SEMILLA
Implementar generación de códigos hash únicos:
- ✅ Usar SHA256 para generar hash
- ✅ Combinar: guestName + checkIn + rs.seed
- ✅ Tomar los primeros 8 caracteres del hash
- ✅ Verificar que no existe en `rs.usedCodes`
- ✅ Si existe, agregar timestamp y volver a hashear
- ✅ Formato: 8 caracteres hexadecimales (0-9, a-f)

### 3. **Generación de Semilla** (Bonus) - SEMILLA ÚNICA
Implementar generación de semilla única en `NewReservationService()`:
- ✅ La semilla actualmente está en 0 (seed := int64(0))
- ✅ Crear una semilla que garantice códigos únicos
- ✅ La semilla debe ser consistente durante la ejecución
- ✅ Reemplazar el valor 0 con una implementación apropiada

**Nota:** Solo estas 3 funciones necesitan implementación. El resto del código ya está listo.

## 🧪 Casos de Prueba

### Caso 1: Reserva Normal
```go
checkIn := time.Date(2024, 12, 25, 15, 0, 0, 0, time.UTC)
checkOut := time.Date(2024, 12, 27, 11, 0, 0, 0, time.UTC)
reservation, err := service.CreateReservation(ctx, 1, "Juan Pérez", checkIn, checkOut)
```

### Caso 2: Concurrencia
```go
// 5 goroutines intentando reservar la misma habitación en las mismas fechas
service.SimulateConcurrentReservations(ctx, 1, 5)
// Solo una debe ser exitosa
```

### Caso 3: Códigos Hash Únicos
```go
// Crear múltiples reservas y verificar códigos hash únicos
reservation1, _ := service.CreateReservation(ctx, 1, "Guest 1", checkIn, checkOut)
reservation2, _ := service.CreateReservation(ctx, 1, "Guest 2", checkIn2, checkOut2)
// reservation1.ReservationCode != reservation2.ReservationCode
// Formato: "a1b2c3d4" (8 caracteres hexadecimales)
```



### Caso 4: Zonas Horarias
```go
// Reserva en hotel de Tokyo (Asia/Tokyo)
// Las fechas deben convertirse correctamente a la zona horaria del hotel
checkIn := time.Date(2024, 12, 31, 20, 0, 0, 0, time.UTC) // 20:00 UTC
// Debe convertirse a 05:00 UTC+1 (14:00 Tokyo time)
```

## 🔧 Configuración del Proyecto

### Sin Base de Datos
El proyecto usa datos en memoria, no requiere configuración de base de datos.

### Estructura de Datos
- **Hoteles**: Almacenados en `rs.hotels` (map[int]*Hotel)
- **Habitaciones**: Almacenados en `rs.rooms` (map[int]*Room)  
- **Reservas**: Almacenados en `rs.reservations` (map[int]*Reservation)
- **Códigos Usados**: Almacenados en `rs.usedCodes` (map[string]bool)
- **Semilla**: `rs.seed` para generación de códigos hash únicos
- **Concurrencia**: Manejada con `sync.RWMutex`

## 📊 Criterios de Evaluación

### ✅ CreateReservation (60%)
- Implementación correcta de la lógica de reservas
- Manejo de concurrencia con mutexes
- Conversión correcta de zonas horarias
- Cálculo de precios por noche
- Manejo de conflictos de fechas

### ✅ generateReservationCodeHash (30%)
- Generación de códigos hash únicos con semilla
- Uso correcto de SHA256
- Verificación de unicidad
- Manejo de colisiones

### ✅ Generación de Semilla (10%)
- Implementación de semilla única
- Consistencia durante la ejecución
- No revelar implementación específica

### ✅ Código Limpio (Bonus)
- Código legible y bien estructurado
- Comentarios apropiados
- Manejo de errores consistente

## 🚀 Cómo Ejecutar

1. **Instalar dependencias:**
   ```bash
   go mod tidy
   ```
2. **Ejecutar el programa:**
   ```bash
   go run main.go
   ```
3. **Ejecutar casos de prueba:**
   ```bash
   # Descomenta las líneas de test en main.go
   go run main.go test_cases.go
   ```

## 💡 Pistas

- Usa `time.LoadLocation()` para cargar zonas horarias
- Usa `rs.mutex.Lock()` para operaciones de escritura críticas
- Usa `rs.mutex.RLock()` para operaciones de lectura concurrente
- Las secciones críticas deben ser lo más cortas posible
- Maneja los errores de concurrencia con mensajes descriptivos
- Para códigos hash: usa `crypto/sha256` y combina guestName + checkIn + rs.seed
- Formato de código: 8 caracteres hexadecimales (0-9, a-f)
- Si el hash existe, agrega timestamp y vuelve a hashear
- **Semilla**: Actualmente está en 0, necesitas implementar una generación única

## ❓ Preguntas Frecuentes

**Q: ¿Puedo usar librerías externas?**
A: Sí, pero solo las necesarias. El código base ya incluye las dependencias básicas.

**Q: ¿Qué pasa si no termino en 20 minutos?**
A: Enfócate en implementar `CreateReservation` completamente, es la parte más importante.

**Q: ¿Cómo manejo las zonas horarias?**
A: Usa `time.LoadLocation()` y `time.Time.In()` para convertir fechas.

**Q: ¿Qué pasa con la semilla que está en 0?**
A: Necesitas implementar una generación de semilla única. Piensa en qué valor garantizaría códigos únicos.

---

**¡Buena suerte! 🍀**
