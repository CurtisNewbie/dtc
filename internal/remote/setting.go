package remote

import (
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	TableRemoteSetting = "remote_setting"
	remoteSettingKey   = "remote_access"
)

type RemoteSetting struct {
	Key     string `gorm:"primaryKey;not null;type:text"`
	Enabled bool   `gorm:"not null;default:false"`
}

func (RemoteSetting) TableName() string {
	return TableRemoteSetting
}

func RemoteEnabled(rail miso.Rail, db *gorm.DB) (bool, error) {
	var row RemoteSetting
	found, err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSetting).
		Eq("key", remoteSettingKey).
		Limit(1).
		ScanAny(&row)
	if err != nil {
		return false, errs.Wrapf(err, "failed to load Remote access setting")
	}
	if !found {
		return false, nil
	}
	return row.Enabled, nil
}

func SetRemoteEnabled(rail miso.Rail, db *gorm.DB, enabled bool) error {
	var row RemoteSetting
	found, err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSetting).
		Eq("key", remoteSettingKey).
		Limit(1).
		ScanAny(&row)
	if err != nil {
		return errs.Wrapf(err, "failed to load Remote access setting")
	}
	if !found {
		if _, err := dbquery.NewQuery(rail, db).
			Table(TableRemoteSetting).
			Create(&RemoteSetting{Key: remoteSettingKey, Enabled: enabled}); err != nil {
			return errs.Wrapf(err, "failed to create Remote access setting")
		}
		return nil
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSetting).
		Eq("key", remoteSettingKey).
		Set("enabled", enabled).
		UpdateAny(); err != nil {
		return errs.Wrapf(err, "failed to update Remote access setting")
	}
	return nil
}
