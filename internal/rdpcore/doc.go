// Package rdp provides a pure Go implementation of the Microsoft Remote Desktop Protocol client.
//
// This package implements MS-RDPBCGR (Remote Desktop Protocol: Basic Connectivity and Graphics Remoting)
// and related specifications to enable connecting to Windows Remote Desktop servers.
// Clipboard file offers and their acknowledgements are delegated to the cliprdr virtual channel.
//
// Basic usage:
//
//	client, err := rdp.NewClient(&rdp.Options{
//	    Host:     "192.168.1.100",
//	    Username: "admin",
//	    Password: "secret",
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer client.Close()
//
//	client.OnBitmap(func(update *rdp.BitmapUpdate) {
//	    // Handle bitmap
//	})
//
//	if err := client.Connect(); err != nil {
//	    log.Fatal(err)
//	}
package rdp
