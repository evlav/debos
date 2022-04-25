/*
Pacstrap Action

Construct the target rootfs with pacstrap tool.

Yaml syntax:
 - action: pacstrap
   config: <in-tree pacman.conf file>
   mirror: <in-tree mirrorlist file>
   packages: <list of packages to install>

Mandatory properties:

 - pacman -- the pacman.conf file which will be used through the process
 - mirror -- the mirrorlist file which will be used through the process

*/
package actions

import (
	"fmt"
	"io/ioutil"
	"os"
	"path"

	"gitlab.collabora.com/archlinux/debos"
	"gitlab.collabora.com/archlinux/fakemachine"
)

type PacstrapAction struct {
	debos.BaseAction `yaml:",inline"`
	Config           string `yaml:"config"`
	Mirror           string `yaml:"mirror"`
	Packages       []string `yaml:"packages"`
}

func (d *PacstrapAction) listOptionFiles(context *debos.DebosContext) ([]string, error) {
	files := []string{}

	if (d.Config == "") {
		return nil, fmt.Errorf("No config file set, aborting.")
	}
	d.Config = debos.CleanPathAt(d.Config, context.RecipeDir)

	if (d.Mirror == "") {
		return nil, fmt.Errorf("No mirror file set, aborting.")
	}
	d.Mirror = debos.CleanPathAt(d.Mirror, context.RecipeDir)

	return files, nil
}

func (d *PacstrapAction) Verify(context *debos.DebosContext) error {
	files, err := d.listOptionFiles(context)
	if err != nil {
		return err
	}

	// Check if all needed files exists
	for _, f := range files {
		if _, err := os.Stat(f); os.IsNotExist(err) {
			return err
		}
	}

	return nil
}


func (d *PacstrapAction) PreMachine(context *debos.DebosContext, m *fakemachine.Machine, args *[]string) error {
	mounts, err := d.listOptionFiles(context)
	if err != nil {
		return err
	}

	// Doesn't do anything really... Only cwd works
	// /tmp/genuine/path/pacman.conf or even /etc/pacman.conf
	for _, mount := range mounts {
		m.AddVolume(path.Dir(mount))
	}

	return nil
}

func (d *PacstrapAction) Run(context *debos.DebosContext) error {
	d.LogStart()

	files := map[string]string {
		"/etc/pacman.conf": d.Config,
		"/etc/pacman.d/mirrorlist": d.Mirror,
	}

	// Copy the config/mirrorlist files
	for dest, src := range files {
		if err := os.MkdirAll(path.Dir(dest), 0755); err != nil {
			return err
		}

		read, err := ioutil.ReadFile(src)
		if err != nil {
			return err
		}

		err = ioutil.WriteFile(dest, read, 0644)
		if err != nil {
			return err
		}
	}

	// Setup the keychain, within the fakemachine instance.
	// Ideally we would not be calling it, yet We lack root permissions,
	// thus cannot access the host one.
	cmdline := []string{"pacman-key", "--init"}
	if err := (debos.Command{}.Run("Pacman-key", cmdline...)); err != nil {
		return fmt.Errorf("Couldn't init pacman keyring: %v", err)
	}

	// XXX: When there's no explicit keyring suite we populate all available
	// Should be keep this as config toggle, downstream, other?
	cmdline = []string{"pacman-key", "--populate"}
	if err := (debos.Command{}.Run("Pacman-key", cmdline...)); err != nil {
		return fmt.Errorf("Couldn't populate pacman keyring: %v", err)
	}

	// Run pacstrap
	cmdline = []string{"pacstrap", context.Rootdir}
	cmdline = append(cmdline, d.Packages...);
	if err := (debos.Command{}.Run("Pacstrap", cmdline...)); err != nil {
		log := path.Join(context.Rootdir, "var/log/pacman.log")
		_ = debos.Command{}.Run("pacstrap.log", "cat", log)
		return err
	}

	return nil
}
