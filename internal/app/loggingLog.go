package app

import (
	"io/ioutil"

	"github.com/sirupsen/logrus"
)

var Log = logrus.New()

func init() {
	//TODO: next add write to file
	if !debug {
		Log.SetOutput(ioutil.Discard)
	}
	Log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	Log.SetLevel(Storage.ServerLogLevel())
}
