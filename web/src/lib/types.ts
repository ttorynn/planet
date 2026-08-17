export enum SegmentType {
	Flight = "FLIGHT",
	Transport = "TRANSPORT",
	Stay = "STAY"
}

export enum TransportType {
	Train = "TRAIN",
	Ride = "RIDE",
	Bus = "BUS"
}

export enum StayType {
	Hotel = "HOTEL",
	Hostel = "HOSTEL",
	Airbnb = "AIRBNB"
}

export interface User {
	id: string;
	email: string;
	firstName: string;
	lastName: string;
	settings?: Settings;
	trips?: Trip[];
}

export interface Settings {
	id: string;
	ownerId: string;
	defCPassen: number;
	defAPassen: number;
	defILPassen: number;
	defISPassen: number;
	defTo: string[];
	defFrom: string[];
	defMinPrice: number;
	defMaxPrice: number;
}

export interface Auth {
	token: string;
	createdDate: string;
	userId: string;
}

export interface Trip {
	id: string;
	userId: string;
	name: string;
	completed: boolean;
	segments?: TripSegment[];
}

export interface TripSegment {
	id: string;
	tripId: string;
	type: SegmentType;
	name: string;
	tracked: boolean;
	flight?: TripFlight;
	transport?: TripTransport;
	stay?: TripStay;
}

export interface TripFlight {
	id: string;
	tripSegId: string;
	to: string[];
	from: string[];
	startDate: string;
	endDate: string;
	numCPassen: number;
	numAPassen: number;
	numILPassen: number;
	numISPassen: number;
	numCarry: number;
	numChecked: number;
	numStops: number;
	minPrice: number;
	maxPrice: number;
	airlines: string[];
}

export interface TripTransport {
	id: string;
	tripSegId: string;
	to: string;
	from: string;
	date: string;
	type: TransportType;
	minPrice: number;
	maxPrice: number;
	minTime: number;
	maxTime: number;
	trainProviders: string[];
	rideProviders: string[];
	busProviders: string[];
}

export interface TripStay {
	id: string;
	tripSegId: string;
	startDate: string;
	endDate: string;
	type: StayType;
	numAdults: number;
	numChild: number;
	minPrice: number;
	maxPrice: number;
	numRooms: number;
	petsAllowed: boolean;
	hotelStars: number;
	hotelRating: number;
	hotelProviders: string[];
	airRating: number;
	airSelfCheck: boolean;
	checkIn: string;
	checkOut: string;
}
