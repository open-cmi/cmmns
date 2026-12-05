package lickeygen

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/open-cmi/cmmns/pkg/licensev2"
	"github.com/open-cmi/gobase/essential/cli"
)

type keygenCommand struct{}

func (c *keygenCommand) Synopsis() string {
	return "generate Ed25519 keypair for v2 licenses"
}

func (c *keygenCommand) Run() error {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	outPriv := fs.String("out-priv", "privkey_v2.pem", "output path for Ed25519 private key PEM")
	outPub := fs.String("out-pub", "pubkey_v2.pem", "output path for Ed25519 public key PEM")
	force := fs.Bool("force", false, "overwrite existing key files")

	if len(os.Args) > 2 {
		if err := fs.Parse(os.Args[2:]); err != nil {
			return err
		}
	}

	if !*force {
		for _, p := range []string{*outPriv, *outPub} {
			if _, err := os.Stat(p); err == nil {
				return fmt.Errorf("file %s already exists (pass -force to overwrite)", p)
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}

	privPEM, pubPEM, err := licensev2.GenerateKeyPairPEM()
	if err != nil {
		return err
	}

	if err := os.WriteFile(*outPriv, privPEM, 0600); err != nil {
		return err
	}
	if err := os.WriteFile(*outPub, pubPEM, 0644); err != nil {
		return err
	}

	fmt.Printf("Generated Ed25519 v2 keypair:\n  private key: %s (mode 0600)\n  public key:  %s (mode 0644)\n", *outPriv, *outPub)
	return nil
}

func init() {
	cli.Register("keygen", &keygenCommand{})
}
