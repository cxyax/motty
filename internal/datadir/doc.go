// Package datadir decides where the application keeps what it saves.
//
// Customer environments have separate subdirectories below the chosen base.
// There are three answers, in this order: the directory an environment variable
// names (a test run, a second profile), the folder beside the program when it is
// a portable copy, and the platform's usual place. A copy is portable when a
// writable folder named PortableName sits next to its executable; it then keeps
// everything there and touches nothing else on the machine.
package datadir
