// Command metalpulse-sign is a release-only tool; it is not distributed to users.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"metalpulse/internal/update"
)

func main() {
	log.SetFlags(0)
	path := flag.String("binary", update.Asset, "path to the final signed macOS binary")
	repo := flag.String("repo", os.Getenv("GITHUB_REPOSITORY"), "GitHub owner/repo")
	tag := flag.String("version", os.Getenv("GITHUB_REF_NAME"), "release tag")
	generate := flag.String("generate", "", "generate a new private seed into a NEW file and print the public key")
	verify := flag.String("verify", "", "path to the signed manifest to verify instead of signing")
	flag.Parse()
	if *verify != "" {
		if e := update.VerifyManifest(*path, *verify, *repo, *tag, strings.TrimSpace(os.Getenv("METALPULSE_PUBLIC_KEY"))); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Verified", *path, *tag)
		return
	}
	if *generate != "" {
		pub, private, e := ed25519.GenerateKey(rand.Reader)
		if e != nil {
			log.Fatal(e)
		}
		f, e := os.OpenFile(*generate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			log.Fatal(e)
		}
		if _, e = fmt.Fprintln(f, base64.StdEncoding.EncodeToString(private.Seed())); e != nil {
			log.Fatal(e)
		}
		if e = f.Close(); e != nil {
			log.Fatal(e)
		}
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return
	}
	data, e := update.SignManifest(*path, *repo, *tag, strings.TrimSpace(os.Getenv("METALPULSE_PUBLIC_KEY")), strings.TrimSpace(os.Getenv("METALPULSE_SIGNING_SEED")))
	if e != nil {
		log.Fatal(e)
	}
	if e = os.WriteFile(update.ManifestName, append(data, '\n'), 0644); e != nil {
		log.Fatal(e)
	}
}
