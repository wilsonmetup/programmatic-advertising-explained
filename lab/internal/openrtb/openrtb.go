// Sottoinsieme minimo di OpenRTB 2.x: solo i campi che il laboratorio usa davvero.
package openrtb

type BidRequest struct {
	ID     string   `json:"id"`
	Imp    []Imp    `json:"imp"`
	Site   *Site    `json:"site,omitempty"`
	User   *User    `json:"user,omitempty"`
	Device *Device  `json:"device,omitempty"`
	TMax   int      `json:"tmax"`
	AT     int      `json:"at"`
	Cur    []string `json:"cur,omitempty"`
}

type Imp struct {
	ID          string  `json:"id"`
	TagID       string  `json:"tagid"`
	Banner      *Banner `json:"banner,omitempty"`
	BidFloor    float64 `json:"bidfloor"`
	BidFloorCur string  `json:"bidfloorcur,omitempty"`
}

type Banner struct {
	W int `json:"w"`
	H int `json:"h"`
}

type Site struct {
	ID     string   `json:"id"`
	Domain string   `json:"domain"`
	Page   string   `json:"page,omitempty"`
	Cat    []string `json:"cat,omitempty"`
}

type User struct {
	ID       string   `json:"id"`
	Segments []string `json:"segments,omitempty"`
}

type Device struct {
	UA  string `json:"ua,omitempty"`
	Geo *Geo   `json:"geo,omitempty"`
}

type Geo struct {
	Country string `json:"country,omitempty"`
	City    string `json:"city,omitempty"`
}

type BidResponse struct {
	ID      string       `json:"id"`
	SeatBid []SeatBid    `json:"seatbid,omitempty"`
	Cur     string       `json:"cur,omitempty"`
	Ext     *ResponseExt `json:"ext,omitempty"`
}

type ResponseExt struct {
	AuctionType   int       `json:"auction_type"`
	TMax          int       `json:"tmax"`
	Floor         float64   `json:"floor"`
	Sold          bool      `json:"sold"`
	ClearingPrice float64   `json:"clearing_price,omitempty"`
	LatencyMs     float64   `json:"latency_ms"`
	Seats         []SeatExt `json:"seats"`
}

type SeatExt struct {
	Seat      string  `json:"seat"`
	Outcome   string  `json:"outcome"`
	Price     float64 `json:"price,omitempty"`
	Campaign  string  `json:"campaign,omitempty"`
	LatencyMs float64 `json:"latency_ms"`
}

type SeatBid struct {
	Seat string `json:"seat"`
	Bid  []Bid  `json:"bid"`
}

type Bid struct {
	ID    string  `json:"id"`
	ImpID string  `json:"impid"`
	Price float64 `json:"price"`
	AdM   string  `json:"adm"`
	NURL  string  `json:"nurl,omitempty"`
	CID   string  `json:"cid,omitempty"`
	CrID  string  `json:"crid,omitempty"`
}

const AuctionPriceMacro = "${AUCTION_PRICE}"
