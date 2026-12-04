package models

import (
	"gopkg.in/check.v1"
)

// Every model has to map onto the tables the migrations create: gorm must be
// able to parse it, and each column it reads or writes must exist. This
// catches a field whose derived column name differs from the real one, which
// would otherwise only show up as a failing query at runtime.
func (s *ModelsSuite) TestModelsMatchSchema(c *check.C) {
	tables := []interface{}{
		&User{}, &Organization{}, &Role{}, &Permission{},
		&Campaign{}, &Event{}, &Result{}, &MailLog{},
		&Group{}, &Target{}, &GroupTarget{},
		&Template{}, &Attachment{}, &Page{}, &SMTP{}, &Header{},
		&IMAP{}, &Webhook{}, &EmailRequest{},
	}
	for _, model := range tables {
		stmt := db.Model(model).Statement
		c.Assert(stmt.Parse(model), check.IsNil, check.Commentf("%T", model))
		c.Assert(db.Migrator().HasTable(stmt.Schema.Table), check.Equals, true,
			check.Commentf("%T: table %q", model, stmt.Schema.Table))
		for _, name := range stmt.Schema.DBNames {
			c.Check(db.Migrator().HasColumn(model, name), check.Equals, true,
				check.Commentf("%T: column %q missing in table %q", model, name, stmt.Schema.Table))
		}
	}
}
