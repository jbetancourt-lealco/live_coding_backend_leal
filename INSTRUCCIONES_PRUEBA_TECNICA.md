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

## 🎯 Tareas a Implementar

### 1. **CreateReservation** (8 minutos)
Implementar la lógica de creación de reservas con:
- ✅ Validación de existencia de habitación
- ✅ Verificación de conflictos de fechas (concurrencia)
- ✅ Cálculo de precio total considerando zona horaria del hotel
- ✅ Operación atómica con mutex para evitar condiciones de carrera
- ✅ Manejo apropiado de errores de concurrencia

**Reglas de negocio:**
- No se pueden hacer reservas superpuestas para la misma habitación
- El precio se calcula por noche en la zona horaria del hotel
- Las fechas de check-in/check-out deben estar en la zona horaria del hotel
- Usar `rs.mutex.Lock()` para operaciones críticas

### 2. **GetReservationsByDateRange** (4 minutos)
Implementar consulta de reservas:
- ✅ Filtrar por habitación y rango de fechas
- ✅ Considerar zona horaria del hotel para las consultas
- ✅ Retornar solo reservas confirmadas
- ✅ Usar `rs.mutex.RLock()` para lectura concurrente

### 3. **CancelReservation** (4 minutos)
Implementar cancelación de reservas:
- ✅ Verificar que la reserva existe y está confirmada
- ✅ Aplicar reglas de cancelación (solo se puede cancelar hasta 24h antes del check-in)
- ✅ Usar `rs.mutex.Lock()` para operaciones críticas

### 4. **GetHotelTimezone** (2 minutos)
Implementar consulta de zona horaria:
- ✅ Obtener zona horaria de un hotel por ID
- ✅ Manejar errores si el hotel no existe
- ✅ Usar `rs.mutex.RLock()` para consistencia (opcional, hoteles son inmutables)

### 5. **Bonus: Manejo de Concurrencia** (2 minutos)
- ✅ Asegurar que el test `SimulateConcurrentReservations` funcione correctamente
- ✅ Solo una reserva debe ser exitosa cuando múltiples usuarios intentan reservar la misma habitación en las mismas fechas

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

### Caso 3: Zona Horaria
```go
// Reserva en hotel de Tokyo (Asia/Tokyo)
// Las fechas deben convertirse correctamente a la zona horaria del hotel
```

## 🔧 Configuración del Proyecto

### Sin Base de Datos
El proyecto usa datos en memoria, no requiere configuración de base de datos.

### Estructura de Datos
- **Hoteles**: Almacenados en `rs.hotels` (map[int]*Hotel)
- **Habitaciones**: Almacenados en `rs.rooms` (map[int]*Room)  
- **Reservas**: Almacenados en `rs.reservations` (map[int]*Reservation)
- **Concurrencia**: Manejada con `sync.RWMutex`

## 📊 Criterios de Evaluación

### ✅ Funcionalidad (40%)
- Implementación correcta de todas las funciones
- Manejo apropiado de errores
- Lógica de negocio correcta

### ✅ Concurrencia (30%)
- Uso correcto de mutexes (Lock/RLock)
- Prevención de condiciones de carrera
- Manejo de conflictos de concurrencia

### ✅ Zonas Horarias (20%)
- Conversión correcta de fechas
- Cálculos de precio en zona horaria del hotel
- Consultas considerando zona horaria

### ✅ Código Limpio (10%)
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

## ❓ Preguntas Frecuentes

**Q: ¿Puedo usar librerías externas?**
A: Sí, pero solo las necesarias. El código base ya incluye las dependencias básicas.

**Q: ¿Qué pasa si no termino en 20 minutos?**
A: Enfócate en implementar `CreateReservation` completamente, es la parte más importante.

**Q: ¿Cómo manejo las zonas horarias?**
A: Usa `time.LoadLocation()` y `time.Time.In()` para convertir fechas.

---

**¡Buena suerte! 🍀**
