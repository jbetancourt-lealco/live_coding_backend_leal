package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// Hotel representa un hotel en el sistema
type Hotel struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	City     string `json:"city"`
	Timezone string `json:"timezone"`
}

// Room representa una habitación de hotel
type Room struct {
	ID      int    `json:"id"`
	HotelID int    `json:"hotel_id"`
	Number  string `json:"number"`
	Type    string `json:"type"`
	Price   int    `json:"price"` // precio en centavos
}

// Reservation representa una reserva
type Reservation struct {
	ID              int       `json:"id"`
	RoomID          int       `json:"room_id"`
	GuestName       string    `json:"guest_name"`
	CheckIn         time.Time `json:"check_in"`
	CheckOut        time.Time `json:"check_out"`
	TotalPrice      int       `json:"total_price"`
	Status          string    `json:"status"`           // "confirmed", "cancelled"
	ReservationCode string    `json:"reservation_code"` // Código único de reserva
	CreatedAt       time.Time `json:"created_at"`
}

// ReservationService maneja las operaciones de reservas
type ReservationService struct {
	hotels       map[int]*Hotel
	rooms        map[int]*Room
	reservations map[int]*Reservation
	usedCodes    map[string]bool // Códigos de reserva ya utilizados
	nextResID    int
	mutex        sync.RWMutex
	seed         int64 // Semilla para generación de códigos hash
}

// NewReservationService crea una nueva instancia del servicio
func NewReservationService() *ReservationService {
	// TODO: Implementar generación de semilla única para códigos hash
	seed := int64(0)

	service := &ReservationService{
		hotels:       make(map[int]*Hotel),
		rooms:        make(map[int]*Room),
		reservations: make(map[int]*Reservation),
		usedCodes:    make(map[string]bool),
		nextResID:    1,
		seed:         seed,
	}

	// Inicializar datos de prueba
	service.initializeTestData()

	return service
}

// CreateReservation crea una nueva reserva con validaciones de concurrencia
func (rs *ReservationService) CreateReservation(ctx context.Context, roomID int, guestName string, checkIn, checkOut time.Time) (*Reservation, error) {
	// TODO: Implementar lógica de reserva con concurrencia
	// - Verificar que la habitación existe
	// - Verificar que no hay conflictos de fechas
	// - Calcular precio total considerando zona horaria del hotel
	// - Generar código de reserva único
	// - Crear la reserva de forma atómica

	return nil, fmt.Errorf("not implemented")
}

// generateReservationCodeHash genera un código de reserva único usando hash
func (rs *ReservationService) generateReservationCodeHash(guestName string, checkIn time.Time) string {
	// TODO: Implementar generación de código hash único
	// - Usar SHA256 para generar hash
	// - Combinar guestName, checkIn y una semilla
	// - Tomar los primeros 8 caracteres del hash
	// - Verificar que no existe en rs.usedCodes
	// - Si existe, agregar timestamp y volver a hashear
	// - Formato: 8 caracteres hexadecimales

	return "NOT_IMPLEMENTED"
}

// SimulateConcurrentReservations simula múltiples reservas concurrentes
func (rs *ReservationService) SimulateConcurrentReservations(ctx context.Context, roomID int, numReservations int) {
	var wg sync.WaitGroup
	errors := make(chan error, numReservations)

	for i := 0; i < numReservations; i++ {
		wg.Add(1)
		go func(guestNum int) {
			defer wg.Done()

			// Crear fechas de reserva (todas para la misma habitación y fechas)
			checkIn := time.Now().AddDate(0, 0, 1) // mañana
			checkOut := checkIn.AddDate(0, 0, 3)   // 3 días después

			_, err := rs.CreateReservation(ctx, roomID, fmt.Sprintf("Guest_%d", guestNum), checkIn, checkOut)
			if err != nil {
				errors <- fmt.Errorf("reservation %d failed: %v", guestNum, err)
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Mostrar errores
	for err := range errors {
		log.Printf("Error: %v", err)
	}
}

func main() {
	// Crear servicio de reservas (con datos de prueba pre-cargados)
	service := NewReservationService()
	ctx := context.Background()

	// Simular reservas concurrentes
	fmt.Println("Simulando reservas concurrentes...")
	service.SimulateConcurrentReservations(ctx, 1, 5) // 5 reservas para la habitación 1

	fmt.Println("Prueba completada")
}

// initializeTestData inicializa los datos de prueba en memoria
func (rs *ReservationService) initializeTestData() {
	// Hoteles con diferentes zonas horarias
	rs.hotels[1] = &Hotel{ID: 1, Name: "Hotel Madrid", City: "Madrid", Timezone: "Europe/Madrid"}
	rs.hotels[2] = &Hotel{ID: 2, Name: "Hotel Tokyo", City: "Tokyo", Timezone: "Asia/Tokyo"}
	rs.hotels[3] = &Hotel{ID: 3, Name: "Hotel New York", City: "New York", Timezone: "America/New_York"}

	// Habitaciones
	rs.rooms[1] = &Room{ID: 1, HotelID: 1, Number: "101", Type: "Standard", Price: 10000} // €100
	rs.rooms[2] = &Room{ID: 2, HotelID: 1, Number: "102", Type: "Deluxe", Price: 15000}   // €150
	rs.rooms[3] = &Room{ID: 3, HotelID: 2, Number: "201", Type: "Standard", Price: 12000} // ¥120
	rs.rooms[4] = &Room{ID: 4, HotelID: 3, Number: "301", Type: "Suite", Price: 20000}    // $200
}
