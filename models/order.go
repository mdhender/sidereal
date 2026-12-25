package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type OrderRevision struct {
	model.Model

	ID          int64      `json:"id"`
	GameID      int64      `json:"game_id"`
	TurnNo      int        `json:"turn_no"`
	SpeciesID   int64      `json:"species_id"`
	RevisionNo  int        `json:"revision_no"`
	Source      string     `json:"source" db:",default"`
	SubmittedBy *int64     `json:"submitted_by"`
	SubmittedAt *time.Time `json:"submitted_at"`
	WithdrawnAt *time.Time `json:"withdrawn_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Order struct {
	model.Model

	ID              int64     `json:"id"`
	OrderRevisionID int64     `json:"order_revision_id"`
	Phase           string    `json:"phase"`
	Seq             int       `json:"seq"`
	Kind            string    `json:"kind"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type OrderCombat struct {
	OrderID         int64   `json:"order_id"`
	BattleX         int     `json:"battle_x"`
	BattleY         int     `json:"battle_y"`
	BattleZ         int     `json:"battle_z"`
	HavenX          *int    `json:"haven_x"`
	HavenY          *int    `json:"haven_y"`
	HavenZ          *int    `json:"haven_z"`
	EngageOption    *int    `json:"engage_option"`
	PN              *int    `json:"pn"`
	Target          *int    `json:"target"`
	TransportAge    *int    `json:"transport_age"`
	WarshipAge      *int    `json:"warship_age"`
	FleetPercent    *int    `json:"fleet_percent"`
	TargetSpeciesID *int64  `json:"target_species_id"`
	DistortedNo     *int    `json:"distorted_no"`
	ShipIdx         *int    `json:"ship_idx"`
	ShipName        *string `json:"ship_name"`
}

type OrderMovement struct {
	OrderID         int64   `json:"order_id"`
	ShipIdx         *int    `json:"ship_idx"`
	ShipName        *string `json:"ship_name"`
	DestX           *int    `json:"dest_x"`
	DestY           *int    `json:"dest_y"`
	DestZ           *int    `json:"dest_z"`
	DestPN          *int    `json:"dest_pn"`
	DestNamplaIdx   *int    `json:"dest_nampla_idx"`
	DestNamplaName  *string `json:"dest_nampla_name"`
	PortalSpeciesID *int64  `json:"portal_species_id"`
	PortalShipIdx   *int    `json:"portal_ship_idx"`
	PortalShipName  *string `json:"portal_ship_name"`
}

type OrderShipAction struct {
	OrderID             int64   `json:"order_id"`
	ProducingNamplaIdx  *int    `json:"producing_nampla_idx"`
	ProducingNamplaName *string `json:"producing_nampla_name"`
	ShipIdx             *int    `json:"ship_idx"`
	ShipName            *string `json:"ship_name"`
	TargetSpeciesID     *int64  `json:"target_species_id"`
	X                   *int    `json:"x"`
	Y                   *int    `json:"y"`
	Z                   *int    `json:"z"`
	Amount              *int    `json:"amount"`
}

type OrderShipBuild struct {
	OrderID             int64   `json:"order_id"`
	ProducingNamplaIdx  *int    `json:"producing_nampla_idx"`
	ProducingNamplaName *string `json:"producing_nampla_name"`
	TargetSpeciesID     *int64  `json:"target_species_id"`
	ShipClass           *string `json:"ship_class"`
	Tonnage             *int    `json:"tonnage"`
	SubLight            bool    `json:"sub_light" db:",default"`
	ShipName            *string `json:"ship_name"`
	TargetShipIdx       *int    `json:"target_ship_idx"`
	SrcShipIdx          *int    `json:"src_ship_idx"`
	SrcShipName         *string `json:"src_ship_name"`
	SrcNamplaIdx        *int    `json:"src_nampla_idx"`
	SrcNamplaName       *string `json:"src_nampla_name"`
	Quantity            *int    `json:"quantity"`
	Amount              *int    `json:"amount"`
}

type OrderItemAction struct {
	OrderID             int64   `json:"order_id"`
	ProducingNamplaIdx  *int    `json:"producing_nampla_idx"`
	ProducingNamplaName *string `json:"producing_nampla_name"`
	TargetSpeciesID     *int64  `json:"target_species_id"`
	Item                *string `json:"item"`
	Quantity            *int    `json:"quantity"`
	SrcShipIdx          *int    `json:"src_ship_idx"`
	SrcShipName         *string `json:"src_ship_name"`
	SrcNamplaIdx        *int    `json:"src_nampla_idx"`
	SrcNamplaName       *string `json:"src_nampla_name"`
	DstShipIdx          *int    `json:"dst_ship_idx"`
	DstShipName         *string `json:"dst_ship_name"`
	DstNamplaIdx        *int    `json:"dst_nampla_idx"`
	DstNamplaName       *string `json:"dst_nampla_name"`
}

type OrderColonyAction struct {
	OrderID          int64   `json:"order_id"`
	NamplaIdx        *int    `json:"nampla_idx"`
	NamplaName       *string `json:"nampla_name"`
	TargetNamplaIdx  *int    `json:"target_nampla_idx"`
	TargetNamplaName *string `json:"target_nampla_name"`
	ShipIdx          *int    `json:"ship_idx"`
	ShipName         *string `json:"ship_name"`
	X                *int    `json:"x"`
	Y                *int    `json:"y"`
	Z                *int    `json:"z"`
	PN               *int    `json:"pn"`
	PlanetName       *string `json:"planet_name"`
	Amount           *int    `json:"amount"`
}

type OrderTechAction struct {
	OrderID             int64   `json:"order_id"`
	ProducingNamplaIdx  *int    `json:"producing_nampla_idx"`
	ProducingNamplaName *string `json:"producing_nampla_name"`
	Tech                *string `json:"tech"`
	Amount              *int    `json:"amount"`
	TargetSpeciesID     *int64  `json:"target_species_id"`
}

type OrderDiplomacy struct {
	OrderID         int64   `json:"order_id"`
	TargetSpeciesID *int64  `json:"target_species_id"`
	Amount          *int    `json:"amount"`
	MessageText     *string `json:"message_text"`
}

func (OrderDiplomacy) TableName() string {
	return "order_diplomacy"
}

func EditSpeciesOrders(game *Game, species *Species) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if species.GameID != game.ID {
			return auth.DenyAsNotFound()
		}
		if species.UserID == nil || *species.UserID != user.ID {
			return auth.Deny("You are not assigned to this species.")
		}
		if !game.IsLaunched() {
			return auth.Deny("Orders are not available until the game has launched.")
		}

		locked, err := IsCurrentTurnLocked(ctx, game.ID)
		if err != nil {
			return err
		}
		if locked {
			return auth.Deny("Orders are locked while the current turn is being processed.")
		}

		return nil
	}
}

func ViewSpeciesOrders(game *Game, turn *Turn, species *Species) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if turn.GameID != game.ID || species.GameID != game.ID {
			return auth.DenyAsNotFound()
		}
		if user.IsAdmin() {
			return nil
		}

		master, err := isGameMasterOf(ctx, game.ID, user.ID)
		if err != nil {
			return err
		}
		if master {
			return nil
		}

		if species.UserID == nil || *species.UserID != user.ID {
			return auth.DenyAsNotFound()
		}
		if !game.IsLaunched() {
			return auth.Deny("Orders are not available until the game has launched.")
		}

		return nil
	}
}
