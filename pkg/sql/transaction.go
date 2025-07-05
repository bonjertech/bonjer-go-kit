package sql

import "gorm.io/gorm"

func (pkg *Sql) Begin(db *gorm.DB) (tx *gorm.DB, err error) {
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err = tx.Error; err != nil {
		return
	}
	return
}

func (pkg *Sql) Commit(tx *gorm.DB) (err error) {
	err = tx.Commit().Error
	if err != nil {
		pkg.log.Logrus.Error(err)
		pkg.Rollback(tx)
	}
	return
}

func (pkg *Sql) Rollback(tx *gorm.DB) {
	err := tx.Rollback().Error
	if err != nil {
		pkg.log.Logrus.Error(err)
	}
}
