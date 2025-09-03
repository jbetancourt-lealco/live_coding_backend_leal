# 💡 Ejemplo de Solución

## CreateReservation - Implementación Completa

```go
func (rs *ReservationService) CreateReservation(ctx context.Context, roomID int, guestName string, checkIn, checkOut time.Time) (*Reservation, error) {
	// Bloquear para operaciones críticas
	rs.mutex.Lock()
	defer rs.mutex.Unlock()

	// 1. Verificar que la habitación existe
	room, exists := rs.rooms[roomID]
	if !exists {
		return nil, fmt.Errorf("habitación no encontrada")
	}

	// 2. Obtener información del hotel
	hotel, exists := rs.hotels[room.HotelID]
	if !exists {
		return nil, fmt.Errorf("hotel no encontrado")
	}

	// 3. Cargar zona horaria del hotel
	location, err := time.LoadLocation(hotel.Timezone)
	if err != nil {
		return nil, fmt.Errorf("error cargando zona horaria %s: %v", hotel.Timezone, err)
	}

	// 4. Convertir fechas a zona horaria del hotel
	checkInLocal := checkIn.In(location)
	checkOutLocal := checkOut.In(location)

	// 5. Verificar que no hay conflictos de fechas
	for _, reservation := range rs.reservations {
		if reservation.RoomID == roomID && reservation.Status == "confirmed" {
			// Verificar solapamiento de fechas
			if (reservation.CheckIn.Before(checkOutLocal) && reservation.CheckOut.After(checkInLocal)) {
				return nil, fmt.Errorf("habitación no disponible en las fechas solicitadas")
			}
		}
	}

	// 6. Calcular precio total (por noche en zona horaria del hotel)
	nights := int(checkOutLocal.Sub(checkInLocal).Hours() / 24)
	if nights <= 0 {
		return nil, fmt.Errorf("fechas de check-in y check-out inválidas")
	}
	
	totalPrice := room.Price * nights

	// 7. Crear la reserva
	reservation := &Reservation{
		ID:         rs.nextResID,
		RoomID:     roomID,
		GuestName:  guestName,
		CheckIn:    checkInLocal,
		CheckOut:   checkOutLocal,
		TotalPrice: totalPrice,
		Status:     "confirmed",
		CreatedAt:  time.Now(),
	}

	// 8. Guardar la reserva
	rs.reservations[rs.nextResID] = reservation
	rs.nextResID++

	return reservation, nil
}
```

## GetReservationsByDateRange - Implementación

```go
func (rs *ReservationService) GetReservationsByDateRange(ctx context.Context, roomID int, start, end time.Time) ([]Reservation, error) {
	// Bloquear para lectura concurrente
	rs.mutex.RLock()
	defer rs.mutex.RUnlock()

	// 1. Obtener información de la habitación y hotel
	room, exists := rs.rooms[roomID]
	if !exists {
		return nil, fmt.Errorf("habitación no encontrada")
	}

	hotel, exists := rs.hotels[room.HotelID]
	if !exists {
		return nil, fmt.Errorf("hotel no encontrado")
	}

	// 2. Cargar zona horaria del hotel
	location, err := time.LoadLocation(hotel.Timezone)
	if err != nil {
		return nil, fmt.Errorf("error cargando zona horaria: %v", err)
	}

	// 3. Convertir fechas a zona horaria del hotel
	startLocal := start.In(location)
	endLocal := end.In(location)

	// 4. Filtrar reservas
	var reservations []Reservation
	for _, reservation := range rs.reservations {
		if reservation.RoomID == roomID && 
		   reservation.Status == "confirmed" &&
		   reservation.CheckIn.After(startLocal) && 
		   reservation.CheckOut.Before(endLocal) {
			reservations = append(reservations, *reservation)
		}
	}

	return reservations, nil
}
```

## CancelReservation - Implementación

```go
func (rs *ReservationService) CancelReservation(ctx context.Context, reservationID int) error {
	// Bloquear para operaciones críticas
	rs.mutex.Lock()
	defer rs.mutex.Unlock()

	// 1. Obtener información de la reserva
	reservation, exists := rs.reservations[reservationID]
	if !exists {
		return fmt.Errorf("reserva no encontrada")
	}

	// 2. Verificar que la reserva está confirmada
	if reservation.Status != "confirmed" {
		return fmt.Errorf("la reserva ya está cancelada")
	}

	// 3. Obtener información del hotel para zona horaria
	room, exists := rs.rooms[reservation.RoomID]
	if !exists {
		return fmt.Errorf("habitación no encontrada")
	}

	hotel, exists := rs.hotels[room.HotelID]
	if !exists {
		return fmt.Errorf("hotel no encontrado")
	}

	// 4. Cargar zona horaria del hotel
	location, err := time.LoadLocation(hotel.Timezone)
	if err != nil {
		return fmt.Errorf("error cargando zona horaria: %v", err)
	}

	// 5. Verificar regla de cancelación (24 horas antes del check-in)
	now := time.Now().In(location)
	checkInLocal := reservation.CheckIn.In(location)
	
	if now.Add(24 * time.Hour).After(checkInLocal) {
		return fmt.Errorf("no se puede cancelar la reserva: menos de 24 horas antes del check-in")
	}

	// 6. Actualizar estado de la reserva
	reservation.Status = "cancelled"

	return nil
}
```

## GetHotelTimezone - Implementación

```go
func (rs *ReservationService) GetHotelTimezone(ctx context.Context, hotelID int) (string, error) {
	// Nota: Los hoteles son inmutables, pero usar RLock() es buena práctica
	// para mantener consistencia en el código
	rs.mutex.RLock()
	defer rs.mutex.RUnlock()

	// Buscar hotel por ID
	hotel, exists := rs.hotels[hotelID]
	if !exists {
		return "", fmt.Errorf("hotel no encontrado")
	}

	return hotel.Timezone, nil
}
```

## 🔑 Puntos Clave de la Implementación

1. **Mutexes**: Uso de `sync.RWMutex` para operaciones atómicas
2. **Bloqueos**: `Lock()` para escritura y `RLock()` para lectura concurrente
3. **Zonas Horarias**: `time.LoadLocation()` y `time.Time.In()` para conversiones
4. **Validaciones**: Verificación de conflictos y reglas de negocio
5. **Manejo de Errores**: Mensajes descriptivos y manejo de casos edge
6. **Concurrencia**: Solo una reserva exitosa cuando múltiples usuarios compiten
7. **Datos en Memoria**: Uso de maps para almacenamiento eficiente
8. **Secciones Críticas**: Mínimas para maximizar concurrencia

Esta implementación maneja correctamente la concurrencia y las zonas horarias, cumpliendo con todos los requerimientos de la prueba técnica.
