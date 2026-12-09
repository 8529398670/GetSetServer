package jobs

import (
	fmt "fmt"

	config "github.com/8529398670/GetSetServer/server/config"
	db "github.com/8529398670/GetSetServer/server/db"
	models "github.com/8529398670/GetSetServer/server/models"
)

// sweepFiles removes what uploads leave behind; see models.SweepFiles. It runs
// with files.enabled off as well: switching uploads off is no reason to keep a
// deleted file past its undo window.
func sweepFiles( store *db.Store , settings *config.Holder ) ( run Func ) {
	run = func() ( note string , err error ) {
		removed , strays , err := models.SweepFiles( store , settings.Get() )
		note = fmt.Sprintf( "removed %d files, %d strays" , removed , strays )
		return
	}
	return
}
