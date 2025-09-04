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
	tc.TestReservationCodes(ctx)
	tc.TestTimezoneHandling(ctx)
	tc.TestSeedGeneration(ctx)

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

	if reservation.ReservationCode == "" || reservation.ReservationCode == "NOT_IMPLEMENTED" {
		log.Printf("❌ Código de reserva no implementado o vacío: %s", reservation.ReservationCode)
		return
	}

	// Verificar formato del código (8 caracteres hexadecimales)
	if len(reservation.ReservationCode) != 8 {
		log.Printf("❌ Código de reserva debe tener 8 caracteres: %s", reservation.ReservationCode)
		return
	}

	fmt.Printf("✅ Reserva creada: ID=%d, Código=%s, Precio=%d centavos\n",
		reservation.ID, reservation.ReservationCode, reservation.TotalPrice)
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

// TestReservationCodes prueba la generación de códigos hash únicos
func (tc *TestCases) TestReservationCodes(ctx context.Context) {
	fmt.Println("\n🎫 Test 3: Códigos Hash Únicos")

	// Limpiar reservas existentes para la habitación 1
	tc.cleanupReservations(ctx, 1)

	// Crear varias reservas y verificar que los códigos son únicos
	var codes []string
	for i := 0; i < 5; i++ {
		checkIn := time.Date(2024, 12, 20+i, 15, 0, 0, 0, time.UTC)
		checkOut := time.Date(2024, 12, 22+i, 11, 0, 0, 0, time.UTC)

		reservation, err := tc.service.CreateReservation(ctx, 1, fmt.Sprintf("Guest_%d", i), checkIn, checkOut)
		if err != nil {
			log.Printf("❌ Error creando reserva %d: %v", i, err)
			continue
		}

		// Verificar que el código no es "NOT_IMPLEMENTED"
		if reservation.ReservationCode == "NOT_IMPLEMENTED" {
			log.Printf("❌ Código de reserva no implementado: %s", reservation.ReservationCode)
			return
		}

		// Verificar formato del código (8 caracteres hexadecimales)
		if len(reservation.ReservationCode) != 8 {
			log.Printf("❌ Código de reserva debe tener 8 caracteres: %s", reservation.ReservationCode)
			return
		}

		codes = append(codes, reservation.ReservationCode)
	}

	// Verificar que todos los códigos son únicos
	codeMap := make(map[string]bool)
	for _, code := range codes {
		if codeMap[code] {
			log.Printf("❌ Código duplicado encontrado: %s", code)
			return
		}
		codeMap[code] = true
	}

	fmt.Printf("✅ Todos los códigos hash son únicos: %v\n", codes)
}

// TestTimezoneHandling prueba el manejo de zonas horarias
func (tc *TestCases) TestTimezoneHandling(ctx context.Context) {
	fmt.Println("\n🌍 Test 4: Manejo de Zonas Horarias")

	// Limpiar reservas existentes para la habitación 3
	tc.cleanupReservations(ctx, 3)

	// Probar reserva en hotel de Tokyo (Asia/Tokyo)
	checkIn := time.Date(2024, 12, 31, 20, 0, 0, 0, time.UTC) // 20:00 UTC
	checkOut := time.Date(2025, 1, 3, 10, 0, 0, 0, time.UTC)  // 10:00 UTC

	reservation, err := tc.service.CreateReservation(ctx, 3, "Tokyo Guest", checkIn, checkOut)
	if err != nil {
		log.Printf("❌ Error en reserva con zona horaria: %v", err)
		return
	}

	// Verificar que las fechas se convirtieron correctamente
	// Tokyo está UTC+9, entonces 20:00 UTC = 05:00+1 día en Tokyo
	if reservation.CheckIn.Hour() != 5 {
		log.Printf("❌ Conversión de zona horaria incorrecta: %s (esperado: 05:00)",
			reservation.CheckIn.Format("15:04"))
		return
	}

	// Verificar que el código de reserva está implementado
	if reservation.ReservationCode == "NOT_IMPLEMENTED" {
		log.Printf("❌ Código de reserva no implementado: %s", reservation.ReservationCode)
		return
	}

	fmt.Printf("✅ Conversión de zona horaria correcta: %s -> %s\n",
		checkIn.Format("2006-01-02 15:04 UTC"),
		reservation.CheckIn.Format("2006-01-02 15:04 UTC"))
}

// TestSeedGeneration prueba la generación de semilla única
func (tc *TestCases) TestSeedGeneration(ctx context.Context) {
	fmt.Println("\n🌱 Test 5: Generación de Semilla")

	// Verificar que la semilla no está en 0 (valor por defecto)
	if tc.service.seed == 0 {
		log.Printf("❌ Semilla no implementada: %d (debería ser diferente de 0)", tc.service.seed)
		return
	}

	// Crear dos servicios diferentes y verificar que tienen semillas diferentes
	service2 := NewReservationService()
	if tc.service.seed == service2.seed {
		log.Printf("❌ Semillas idénticas: %d (deberían ser diferentes)", tc.service.seed)
		return
	}

	fmt.Printf("✅ Semilla implementada correctamente: %d\n", tc.service.seed)
	fmt.Printf("✅ Semillas únicas entre servicios: %d vs %d\n", tc.service.seed, service2.seed)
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
