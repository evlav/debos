/*
Pack Action

Create tarball with filesystem.

Yaml syntax:
 - action: pack
   file: filename.ext
   compression: gz

Mandatory properties:

- file -- name of the output tarball, relative to the artifact directory.

Optional properties:

- compression -- compression type to use. Currently only 'gz', 'bzip2' and 'xz'
compression types are supported. No compression will be performed if unset.

*/
package actions

import (
	"log"
	"path"

	"gitlab.collabora.com/archlinux/debos"
)

type PackAction struct {
	debos.BaseAction `yaml:",inline"`
	Compression      string
	File             string
}

func (pf *PackAction) Run(context *debos.DebosContext) error {
	pf.LogStart()
	outfile := path.Join(context.Artifactdir, pf.File)

	var tarOpt = "cf"
	tarOpts := map[string]string{
		"gz":    "z",
		"bzip2": "j",
		"xz":    "J",
	}

	if tarOptCompression := tarOpts[pf.Compression]; len(tarOptCompression) > 0 {
		tarOpt += tarOptCompression
	}

	log.Printf("Compressing to %s\n", outfile)
	return debos.Command{}.Run("Packing", "tar", tarOpt, outfile,
		"--xattrs", "--xattrs-include=*.*",
		"-C", context.Rootdir, ".")
}
