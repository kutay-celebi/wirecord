// Package nameserver tells Windows where to ask for the names of Discord.
//
// WireSock takes DNS queries into the tunnel only on one network adapter. A
// computer that is connected twice, such as over two Wi-Fi bands, also asks the
// router on the other one, and Windows uses the answer that comes first. That
// can be the wrong address of a network that blocks Discord.
package nameserver
