package model

type SegmentType string

const (
	SegmentFlight    SegmentType = "FLIGHT"
	SegmentTransport SegmentType = "TRANSPORT"
	SegmentStay      SegmentType = "STAY"
)

type TransportType string

const (
	TransportTrain TransportType = "TRAIN"
	TransportRide  TransportType = "RIDE"
	TransportBus   TransportType = "BUS"
)

type StayType string

const (
	StayHotel  StayType = "HOTEL"
	StayHostel StayType = "HOSTEL"
	StayAirbnb StayType = "AIRBNB"
)

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	Settings  *Settings `json:"settings,omitempty"`
	Trips     []Trip    `json:"trips,omitempty"`
}

type Settings struct {
	ID          string   `json:"id"`
	OwnerID     string   `json:"ownerId"`
	DefCPassen  int      `json:"defCPassen"`
	DefAPassen  int      `json:"defAPassen"`
	DefILPassen int      `json:"defILPassen"`
	DefISPassen int      `json:"defISPassen"`
	DefTo       []string `json:"defTo"`
	DefFrom     []string `json:"defFrom"`
	DefMinPrice int      `json:"defMinPrice"`
	DefMaxPrice int      `json:"defMaxPrice"`
}

type Auth struct {
	Token       string `json:"token"`
	CreatedDate string `json:"createdDate"`
	UserID      string `json:"userId"`
}

type Trip struct {
	ID        string        `json:"id"`
	UserID    string        `json:"userId"`
	Name      string        `json:"name"`
	Completed bool          `json:"completed"`
	Segments  []TripSegment `json:"segments,omitempty"`
}

// One of Flight/Transport/Stay is non-nil, matching Type
type TripSegment struct {
	ID        string         `json:"id"`
	TripID    string         `json:"tripId"`
	Type      SegmentType    `json:"type"`
	Name      string         `json:"name"`
	Tracked   bool           `json:"tracked"`
	Flight    *TripFlight    `json:"flight,omitempty"`
	Transport *TripTransport `json:"transport,omitempty"`
	Stay      *TripStay      `json:"stay,omitempty"`
}

type TripFlight struct {
	ID          string   `json:"id"`
	TripSegID   string   `json:"tripSegId"`
	To          []string `json:"to"`
	From        []string `json:"from"`
	StartDate   string   `json:"startDate"`
	EndDate     string   `json:"endDate"`
	NumCPassen  int      `json:"numCPassen"`
	NumAPassen  int      `json:"numAPassen"`
	NumILPassen int      `json:"numILPassen"`
	NumISPassen int      `json:"numISPassen"`
	NumCarry    int      `json:"numCarry"`
	NumChecked  int      `json:"numChecked"`
	NumStops    int      `json:"numStops"`
	MinPrice    int      `json:"minPrice"`
	MaxPrice    int      `json:"maxPrice"`
	Airlines    []string `json:"airlines"`
}

type TripTransport struct {
	ID             string        `json:"id"`
	TripSegID      string        `json:"tripSegId"`
	To             string        `json:"to"`
	From           string        `json:"from"`
	Date           string        `json:"date"`
	Type           TransportType `json:"type"`
	MinPrice       int           `json:"minPrice"`
	MaxPrice       int           `json:"maxPrice"`
	MinTime        int           `json:"minTime"`
	MaxTime        int           `json:"maxTime"`
	TrainProviders []string      `json:"trainProviders"`
	RideProviders  []string      `json:"rideProviders"`
	BusProviders   []string      `json:"busProviders"`
}

type TripStay struct {
	ID             string   `json:"id"`
	TripSegID      string   `json:"tripSegId"`
	StartDate      string   `json:"startDate"`
	EndDate        string   `json:"endDate"`
	Type           StayType `json:"type"`
	NumAdults      int      `json:"numAdults"`
	NumChild       int      `json:"numChild"`
	MinPrice       int      `json:"minPrice"`
	MaxPrice       int      `json:"maxPrice"`
	NumRooms       int      `json:"numRooms"`
	PetsAllowed    bool     `json:"petsAllowed"`
	HotelStars     int      `json:"hotelStars"`
	HotelRating    int      `json:"hotelRating"`
	HotelProviders []string `json:"hotelProviders"`
	AirRating      int      `json:"airRating"`
	AirSelfCheck   bool     `json:"airSelfCheck"`
	CheckIn        string   `json:"checkIn"`
	CheckOut       string   `json:"checkOut"`
}
