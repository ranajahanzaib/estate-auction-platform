package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func seed() {
	ctx := context.Background()
	var exists bool
	db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM organizations WHERE name='LotNight Demo')`).Scan(&exists)
	if exists {
		return
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		log.Print(e)
		return
	}
	defer tx.Rollback(ctx)
	var org, user, estate string
	run := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	run(tx.QueryRow(ctx, `INSERT INTO organizations(name) VALUES('LotNight Demo') RETURNING id::text`).Scan(&org))
	pw, _ := bcrypt.GenerateFromPassword([]byte(os.Getenv("DEMO_PASSWORD")), bcrypt.DefaultCost)
	run(tx.QueryRow(ctx, `INSERT INTO users(email,password_hash,verified) VALUES('operator@lotnight.local',$1,true) RETURNING id::text`, string(pw)).Scan(&user))
	_, e = tx.Exec(ctx, `INSERT INTO organization_members VALUES($1,$2,'operator')`, org, user)
	run(e)
	_, e = tx.Exec(ctx, `INSERT INTO users(email,password_hash,verified) VALUES('bidder@lotnight.local',$1,true)`, string(pw))
	run(e)
	run(tx.QueryRow(ctx, `INSERT INTO estates(organization_id,slug,title,description,city,address,state,demo) VALUES($1,'maplewood-estate','The Maplewood Estate','A thoughtfully assembled collection of mid-century furnishings, household pieces, and workshop essentials.','Hudson, NY','Private address','Preview',true) RETURNING id::text`, org).Scan(&estate))
	rooms := []struct{ name, cat, img, items string }{
		{"Living Room", "Furniture", "/sofa.jpg", "Walnut three-seat sofa|Oak side table|Linen accent chair|Brass floor lamp|Wool area rug|Walnut media console|Ceramic table lamp|Leather lounge chair|Round coffee table|Framed landscape print|Oak bookcase|Glass display cabinet|Woven footstool|Marble side table|Vintage mantel clock|Stoneware vase|Bronze candle holders|Oak writing desk|Bouclé armchair|Wooden room divider"},
		{"Dining Room", "Furniture", "/estate.jpg", "Oak dining table|Walnut dining chairs|Glass pendant light|Maple sideboard|Porcelain dinner service|Silver serving tray|Linen tablecloth|Crystal stemware|Wooden serving bowl|Brass candlesticks|Wall mirror|Ceramic platter"},
		{"Kitchen", "Kitchen", "/interior.jpg", "Cast iron skillet|Copper saucepan|Stand mixer|Chef knife set|Enamel stockpot|Ceramic mixing bowls|Glass storage jars|French press|Electric kettle|Baking sheet set|Waffle iron|Cutting board|Stainless colander|Stoneware mugs|Tea service|Rolling pin"},
		{"Bedrooms", "Furniture", "/estate.jpg", "Maple dresser|Oak bedside table|Brass reading lamp|Wool blanket|Wooden bed frame|Linen quilt|Chest of drawers|Wicker hamper|Vanity mirror|Velvet bench|Cotton curtains|Cedar chest|Reading chair|Bedside cabinet|Woven rug|Table clock|Linen pillow set|Wooden wardrobe"},
		{"Garage", "Tools", "/interior.jpg", "Socket wrench set|Rolling tool cabinet|Garden cart|Cordless drill|Bench vise|Extension ladder|Air compressor|Work gloves|Storage shelving|Hose reel|Shop vacuum|Battery charger|Hand truck|Tool chest"},
		{"Workshop", "Tools", "/interior.jpg", "Woodworking plane|Chisel set|Claw hammer|Carpenter square|Folding workbench|C clamp set|Measuring tape|Hand saw|Router bits|Tool organizer|Safety goggles|Sharpening stones"},
		{"Garden", "Garden", "/lamp.jpg", "Terracotta planters|Garden bench|Watering can|Pruning shears|Garden spade|Outdoor lantern|Wrought iron trellis|Potting table"},
	}
	n := 0
	for _, room := range rooms {
		var rid string
		run(tx.QueryRow(ctx, `INSERT INTO estate_rooms(estate_id,name) VALUES($1,$2) RETURNING id::text`, estate, room.name).Scan(&rid))
		for _, item := range strings.Split(room.items, "|") {
			n++
			_, e = tx.Exec(ctx, `INSERT INTO lots(estate_id,room_id,number,title,description,category,condition,opening,increment,estimate_low,estimate_high,image,state) VALUES($1,$2,$3,$4,$5,$6,'Used; inspect photographs and confirm dimensions at pickup.',$7::bigint,2500, $7::bigint*2,$7::bigint*6,$8,'DRAFT')`, estate, rid, n, item, fmt.Sprintf("%s from the Maplewood property. Local pickup only.", item), room.cat, int64(2500+(n%8)*2500), room.img)
			run(e)
		}
	}
	_, e = tx.Exec(ctx, `INSERT INTO pickup_windows(estate_id,starts_at,capacity) VALUES($1,now()+interval '7 days',20),($1,now()+interval '7 days 2 hours',20)`, estate)
	run(e)
	var buyer, second, room, invoice, window string
	run(tx.QueryRow(ctx, "SELECT id::text FROM users WHERE email='bidder@lotnight.local'").Scan(&buyer))
	run(tx.QueryRow(ctx, `INSERT INTO estates(organization_id,slug,title,description,city,state,demo) VALUES($1,'riverside-collection','Riverside Collection','A fictional estate in pickup coordination.','Kingston, NY','Pickup',true) RETURNING id::text`, org).Scan(&second))
	run(tx.QueryRow(ctx, `INSERT INTO estate_rooms(estate_id,name) VALUES($1,'Study') RETURNING id::text`, second).Scan(&room))
	var soldLot string
	run(tx.QueryRow(ctx, `INSERT INTO lots(estate_id,room_id,number,title,description,condition,opening,increment,price,winner,state,image) VALUES($1,$2,1,'Oak writing table','Local pickup only.','Used, surface wear.',5000,2500,7500,$3,'SOLD','/estate.jpg') RETURNING id::text`, second, room, buyer).Scan(&soldLot))
	_, e = tx.Exec(ctx, `INSERT INTO bids(lot_id,user_id,amount,request_key) VALUES($1,$2,7500,'demo-seed-riverside')`, soldLot, buyer)
	run(e)
	_, e = tx.Exec(ctx, `INSERT INTO bidder_registrations VALUES($1,$2,true,1)`, second, buyer)
	run(e)
	_, e = tx.Exec(ctx, `INSERT INTO lots(estate_id,room_id,number,title,condition,opening,increment,state,image) VALUES($1,$2,2,'Reading lamp','Used, tested visually only.',2500,1000,'UNSOLD','/lamp.jpg')`, second, room)
	run(e)
	run(tx.QueryRow(ctx, `INSERT INTO invoices(estate_id,user_id,hammer,premium,tax,currency,status) VALUES($1,$2,7500,1125,0,'USD','paid') RETURNING id::text`, second, buyer).Scan(&invoice))
	_, e = tx.Exec(ctx, `INSERT INTO invoice_items VALUES($1,$2,7500)`, invoice, soldLot)
	run(e)
	_, e = tx.Exec(ctx, `INSERT INTO payments(invoice_id,provider_ref,amount) VALUES($1,'demo:riverside',8625)`, invoice)
	run(e)
	run(tx.QueryRow(ctx, `INSERT INTO pickup_windows(estate_id,starts_at,capacity) VALUES($1,now()+interval '3 days',10) RETURNING id::text`, second).Scan(&window))
	_, e = tx.Exec(ctx, `INSERT INTO pickup_bookings(window_id,invoice_id) VALUES($1,$2)`, window, invoice)
	run(e)
	_, e = tx.Exec(ctx, `INSERT INTO estates(organization_id,slug,title,description,city,state,demo) VALUES($1,'willow-house','Willow House','A property in catalog preparation.','Beacon, NY','Cataloging',true)`, org)
	run(e)

	run(tx.Commit(ctx))
}
