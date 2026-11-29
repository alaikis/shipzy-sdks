package zymeup

// ZymeupClient is the main entry point for the Zymeup Go SDK v2.0.0
type ZymeupClient struct {
	Epod            *EpodClient
	Order           *OrderClient
	Ecmr            *EcmrClient
	Address         *AddressClient
	Activation      *ActivationClient
	AgeVerification *AgeVerificationClient
	PickupPoint     *PickupPointClient
	Product         *ProductClient
	Finance         *FinanceClient
	SupportTicket   *SupportTicketClient
	Validation      *ValidationClient
	// Change: compliance-battery-followups-closure — 电池护照模块
	Battery *BatteryPassportClient
}

// NewZymeupClient creates a new ZymeupClient with the given API key
func NewZymeupClient(apiKey string) *ZymeupClient {
	c := NewClient(apiKey)
	return &ZymeupClient{
		Epod:            NewEpodClient(c),
		Order:           NewOrderClient(c),
		Ecmr:            NewEcmrClient(c),
		Address:         NewAddressClient(c),
		Activation:      NewActivationClient(c),
		AgeVerification: NewAgeVerificationClient(c),
		PickupPoint:     NewPickupPointClient(c),
		Product:         NewProductClient(c),
		Finance:         NewFinanceClient(c),
		SupportTicket:   NewSupportTicketClient(c),
		Validation:      NewValidationClient(c),
		Battery:         NewBatteryPassportClient(c),
	}
}
