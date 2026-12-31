// Command serve runs the plugin as a file of its own, on the descriptors core hands it.
package main

import (
	pkg "github.com/opencharly/plugin-package"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(pkg.NewServer()) }
