package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// TestCases contiene todos los casos de prueba para validar la implementación
type TestCases struct {
	service *ReservationService
}

// NewTestCases crea una nueva instancia de casos de prueba
func NewTestCases(service *ReservationService) *TestCases {
	return &TestCases{service: service}
}

// RunAllTests ejecuta todos los casos de prueba
func (tc *TestCases) RunAllTests(ctx context.Context) {
	fmt.Println("🧪 Ejecutando casos de prueba...")

	tc.TestBasicReservation(ctx)
	tc.TestConcurrentReservations(ctx)
	tc.TestTimezoneHandling(ctx)
	tc.TestDateRangeQuery(ctx)
	tc.TestCancellationRules(ctx)

	fmt.Println("✅ Todos los casos de prueba completados")
}

// TestBasicReservation prueba la creación básica de reservas
func (tc *TestCases) TestBasicReservation(ctx context.Context) {
	fmt.Println("\n📋 Test 1: Reserva Básica")

	// Crear fechas en UTC
	checkIn := time.Date(2024, 12, 25, 15, 0, 0, 0, time.UTC)
	checkOut := time.Date(2024, 12, 27, 11, 0, 0, 0, time.UTC)

	reservation, err := tc.service.CreateReservation(ctx, 1, "Juan Pérez", checkIn, checkOut)
	if err != nil {
		log.Printf("❌ Error en reserva básica: %v", err)
		return
	}

	if reservation == nil {
		log.Printf("❌ Reserva es nil")
		return
	}

	fmt.Printf("✅ Reserva creada: ID=%d, Precio=%d centavos\n", reservation.ID, reservation.TotalPrice)
}

// TestConcurrentReservations prueba reservas concurrentes
func (tc *TestCases) TestConcurrentReservations(ctx context.Context) {
	fmt.Println("\n🔄 Test 2: Reservas Concurrentes")

	// Limpiar reservas existentes para la habitación 2
	tc.cleanupReservations(ctx, 2)

	// Simular 3 reservas concurrentes para la misma habitación y fechas
	var successCount int
	var wg sync.WaitGroup
	results := make(chan bool, 3)

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(guestNum int) {
			defer wg.Done()

			checkIn := time.Date(2024, 12, 30, 15, 0, 0, 0, time.UTC)
			checkOut := time.Date(2025, 1, 2, 11, 0, 0, 0, time.UTC)

			_, err := tc.service.CreateReservation(ctx, 2, fmt.Sprintf("Guest_%d", guestNum), checkIn, checkOut)
			results <- err == nil
		}(i)
	}

	wg.Wait()
	close(results)

	for success := range results {
		if success {
			successCount++
		}
	}

	if successCount == 1 {
		fmt.Printf("✅ Concurrencia manejada correctamente: %d/3 reservas exitosas\n", successCount)
	} else {
		fmt.Printf("❌ Error en concurrencia: %d/3 reservas exitosas (debería ser 1)\n", successCount)
	}
}

// TestTimezoneHandling prueba el manejo de zonas horarias
func (tc *TestCases) TestTimezoneHandling(ctx context.Context) {
	fmt.Println("\n🌍 Test 3: Manejo de Zonas Horarias")

	// Probar con hotel de Tokyo (Asia/Tokyo)
	timezone, err := tc.service.GetHotelTimezone(ctx, 2)
	if err != nil {
		log.Printf("❌ Error obteniendo zona horaria: %v", err)
		return
	}

	if timezone != "Asia/Tokyo" {
		log.Printf("❌ Zona horaria incorrecta: %s (esperado: Asia/Tokyo)", timezone)
		return
	}

	fmt.Printf("✅ Zona horaria correcta: %s\n", timezone)

	// Probar reserva con conversión de zona horaria
	checkIn := time.Date(2024, 12, 31, 20, 0, 0, 0, time.UTC) // 20:00 UTC
	checkOut := time.Date(2025, 1, 3, 10, 0, 0, 0, time.UTC)  // 10:00 UTC

	reservation, err := tc.service.CreateReservation(ctx, 3, "Tokyo Guest", checkIn, checkOut)
	if err != nil {
		log.Printf("❌ Error en reserva con zona horaria: %v", err)
		return
	}

	fmt.Printf("✅ Reserva con zona horaria creada: ID=%d\n", reservation.ID)
}

// TestDateRangeQuery prueba la consulta por rango de fechas
func (tc *TestCases) TestDateRangeQuery(ctx context.Context) {
	fmt.Println("\n📅 Test 4: Consulta por Rango de Fechas")

	// Crear algunas reservas de prueba
	roomID := 1
	baseDate := time.Date(2024, 12, 20, 0, 0, 0, 0, time.UTC)

	// Reserva 1: 20-22 dic
	checkIn1 := baseDate.AddDate(0, 0, 0)
	checkOut1 := baseDate.AddDate(0, 0, 2)
	tc.service.CreateReservation(ctx, roomID, "Guest 1", checkIn1, checkOut1)

	// Reserva 2: 25-27 dic
	checkIn2 := baseDate.AddDate(0, 0, 5)
	checkOut2 := baseDate.AddDate(0, 0, 7)
	tc.service.CreateReservation(ctx, roomID, "Guest 2", checkIn2, checkOut2)

	// Consultar reservas del 20-30 de diciembre
	start := baseDate
	end := baseDate.AddDate(0, 0, 10)

	reservations, err := tc.service.GetReservationsByDateRange(ctx, roomID, start, end)
	if err != nil {
		log.Printf("❌ Error en consulta por rango: %v", err)
		return
	}

	if len(reservations) >= 2 {
		fmt.Printf("✅ Consulta por rango exitosa: %d reservas encontradas\n", len(reservations))
	} else {
		fmt.Printf("❌ Consulta por rango falló: %d reservas encontradas (esperado: >=2)\n", len(reservations))
	}
}

// TestCancellationRules prueba las reglas de cancelación
func (tc *TestCases) TestCancellationRules(ctx context.Context) {
	fmt.Println("\n❌ Test 5: Reglas de Cancelación")

	// Crear una reserva para mañana (debe ser cancelable)
	checkIn := time.Now().AddDate(0, 0, 1)
	checkOut := checkIn.AddDate(0, 0, 2)

	reservation, err := tc.service.CreateReservation(ctx, 4, "Cancelable Guest", checkIn, checkOut)
	if err != nil {
		log.Printf("❌ Error creando reserva para cancelación: %v", err)
		return
	}

	// Intentar cancelar
	err = tc.service.CancelReservation(ctx, reservation.ID)
	if err != nil {
		log.Printf("❌ Error cancelando reserva: %v", err)
		return
	}

	fmt.Printf("✅ Cancelación exitosa: Reserva %d cancelada\n", reservation.ID)

	// Crear una reserva para hoy (no debe ser cancelable)
	checkInToday := time.Now()
	checkOutToday := checkInToday.AddDate(0, 0, 1)

	reservationToday, err := tc.service.CreateReservation(ctx, 4, "Non-cancelable Guest", checkInToday, checkOutToday)
	if err != nil {
		log.Printf("❌ Error creando reserva no cancelable: %v", err)
		return
	}

	// Intentar cancelar (debe fallar)
	err = tc.service.CancelReservation(ctx, reservationToday.ID)
	if err != nil {
		fmt.Printf("✅ Cancelación bloqueada correctamente: %v\n", err)
	} else {
		fmt.Printf("❌ Cancelación debería haber fallado para reserva de hoy\n")
	}
}

// cleanupReservations limpia las reservas de una habitación específica
func (tc *TestCases) cleanupReservations(ctx context.Context, roomID int) {
	// Limpiar reservas existentes para la habitación especificada
	tc.service.mutex.Lock()
	defer tc.service.mutex.Unlock()

	for id, reservation := range tc.service.reservations {
		if reservation.RoomID == roomID {
			delete(tc.service.reservations, id)
		}
	}
}
