package client_test

// You MUST NOT change these default imports.  ANY additional imports may
// break the autograder and everyone will be sad.

import (
	// Some imports use an underscore to prevent the compiler from complaining
	// about unused imports.
	_ "encoding/hex"
	_ "errors"
	_ "strconv"
	_ "strings"
	"testing"

	_ "github.com/google/uuid"

	// A "dot" import is used here so that the functions in the ginko and gomega
	// modules can be used without an identifier. For example, Describe() and
	// Expect() instead of ginko.Describe() and gomega.Expect().
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	userlib "github.com/cs161-staff/project2-userlib"

	"github.com/cs161-staff/project2-starter-code/client"
)

func TestSetupAndExecution(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Client Tests")
}

// ================================================
// Global Variables (feel free to add more!)
// ================================================
const defaultPassword = "password"
const emptyString = ""
const contentOne = "Bitcoin is Nick's favorite "
const contentTwo = "digital "
const contentThree = "cryptocurrency!"

// ================================================
// Helper functions (no extra imports needed)
// ================================================

// containsBytes reports whether needle appears anywhere inside hay.
func containsBytes(hay []byte, needle []byte) bool {
	if len(needle) == 0 {
		return true
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// repeatByte returns n copies of b.
func repeatByte(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

// snapshotDatastore copies every Datastore entry (UUID string -> value).
func snapshotDatastore() map[string]string {
	snap := map[string]string{}
	for k, v := range userlib.DatastoreGetMap() {
		snap[k.String()] = string(v)
	}
	return snap
}

// tamperChanged corrupts every Datastore entry that is new or modified since `before`.
func tamperChanged(before map[string]string) {
	for k, v := range userlib.DatastoreGetMap() {
		old, existed := before[k.String()]
		if !existed || old != string(v) {
			bad := append([]byte{}, v...)
			if len(bad) == 0 {
				bad = []byte{1}
			} else {
				bad[len(bad)/2] ^= 0xff
			}
			userlib.DatastoreSet(k, bad)
		}
	}
}

// deleteChanged deletes every Datastore entry that is new or modified since `before`.
func deleteChanged(before map[string]string) {
	for k, v := range userlib.DatastoreGetMap() {
		old, existed := before[k.String()]
		if !existed || old != string(v) {
			userlib.DatastoreDelete(k)
		}
	}
}

// forEachTampered corrupts each Datastore entry one at a time, runs probe, then restores it.
func forEachTampered(probe func()) {
	for k, v := range userlib.DatastoreGetMap() {
		orig := append([]byte{}, v...)
		bad := append([]byte{}, v...)
		if len(bad) == 0 {
			bad = []byte{1}
		} else {
			bad[len(bad)/2] ^= 0xff
		}
		userlib.DatastoreSet(k, bad)
		probe()
		userlib.DatastoreSet(k, orig)
	}
}

// forEachDeleted deletes each Datastore entry one at a time, runs probe, then restores it.
func forEachDeleted(probe func()) {
	for k, v := range userlib.DatastoreGetMap() {
		orig := append([]byte{}, v...)
		userlib.DatastoreDelete(k)
		probe()
		userlib.DatastoreSet(k, orig)
	}
}

// totalDatastoreBytes sums the size of every value in Datastore.
func totalDatastoreBytes() int {
	total := 0
	for _, v := range userlib.DatastoreGetMap() {
		total += len(v)
	}
	return total
}

// ================================================
// Describe(...) blocks help you organize your tests
// into functional categories. They can be nested into
// a tree-like structure.
// ================================================

var _ = Describe("Client Tests", func() {

	// A few user declarations that may be used for testing. Remember to initialize these before you
	// attempt to use them!
	var alice *client.User
	var bob *client.User
	var charles *client.User
	// var doris *client.User
	// var eve *client.User
	// var frank *client.User
	// var grace *client.User
	// var horace *client.User
	// var ira *client.User

	// These declarations may be useful for multi-session testing.
	var alicePhone *client.User
	var aliceLaptop *client.User
	var aliceDesktop *client.User

	var err error

	// A bunch of filenames that may be useful.
	aliceFile := "aliceFile.txt"
	bobFile := "bobFile.txt"
	charlesFile := "charlesFile.txt"
	// dorisFile := "dorisFile.txt"
	// eveFile := "eveFile.txt"
	// frankFile := "frankFile.txt"
	// graceFile := "graceFile.txt"
	// horaceFile := "horaceFile.txt"
	// iraFile := "iraFile.txt"

	// Helper: measure the Datastore bandwidth used by a particular operation.
	measureBandwidth := func(probe func()) (bandwidth int) {
		before := userlib.DatastoreGetBandwidth()
		probe()
		after := userlib.DatastoreGetBandwidth()
		return after - before
	}

	// Helper: sender invites receiver, receiver accepts. Fails the test on any error.
	share := func(sender *client.User, senderName string, senderFile string,
		receiver *client.User, receiverName string, receiverFile string) {
		invite, e := sender.CreateInvitation(senderFile, receiverName)
		Expect(e).To(BeNil())
		e = receiver.AcceptInvitation(senderName, invite, receiverFile)
		Expect(e).To(BeNil())
	}

	// Helper: assert a user loads exactly the expected content.
	expectContent := func(u *client.User, filename string, expected string) {
		data, e := u.LoadFile(filename)
		Expect(e).To(BeNil())
		Expect(data).To(Equal([]byte(expected)))
	}

	BeforeEach(func() {
		// This runs before each test within this Describe block (including nested tests).
		// Here, we reset the state of Datastore and Keystore so that tests do not interfere with each other.
		// We also initialize
		userlib.DatastoreClear()
		userlib.KeystoreClear()
	})

	Describe("Basic Tests", func() {

		Specify("Basic Test: Testing InitUser/GetUser on a single user.", func() {
			userlib.DebugMsg("Initializing user Alice.")
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			userlib.DebugMsg("Getting user Alice.")
			aliceLaptop, err = client.GetUser("alice", defaultPassword)
			Expect(err).To(BeNil())
		})

		Specify("Basic Test: Testing Single User Store/Load/Append.", func() {
			userlib.DebugMsg("Initializing user Alice.")
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			userlib.DebugMsg("Storing file data: %s", contentOne)
			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			userlib.DebugMsg("Appending file data: %s", contentTwo)
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())

			userlib.DebugMsg("Appending file data: %s", contentThree)
			err = alice.AppendToFile(aliceFile, []byte(contentThree))
			Expect(err).To(BeNil())

			userlib.DebugMsg("Loading file...")
			data, err := alice.LoadFile(aliceFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne + contentTwo + contentThree)))
		})

		Specify("Basic Test: Testing Create/Accept Invite Functionality with multiple users and multiple instances.", func() {
			userlib.DebugMsg("Initializing users Alice (aliceDesktop) and Bob.")
			aliceDesktop, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			userlib.DebugMsg("Getting second instance of Alice - aliceLaptop")
			aliceLaptop, err = client.GetUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			userlib.DebugMsg("aliceDesktop storing file %s with content: %s", aliceFile, contentOne)
			err = aliceDesktop.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			userlib.DebugMsg("aliceLaptop creating invite for Bob.")
			invite, err := aliceLaptop.CreateInvitation(aliceFile, "bob")
			Expect(err).To(BeNil())

			userlib.DebugMsg("Bob accepting invite from Alice under filename %s.", bobFile)
			err = bob.AcceptInvitation("alice", invite, bobFile)
			Expect(err).To(BeNil())

			userlib.DebugMsg("Bob appending to file %s, content: %s", bobFile, contentTwo)
			err = bob.AppendToFile(bobFile, []byte(contentTwo))
			Expect(err).To(BeNil())

			userlib.DebugMsg("aliceDesktop appending to file %s, content: %s", aliceFile, contentThree)
			err = aliceDesktop.AppendToFile(aliceFile, []byte(contentThree))
			Expect(err).To(BeNil())

			userlib.DebugMsg("Checking that aliceDesktop sees expected file data.")
			data, err := aliceDesktop.LoadFile(aliceFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne + contentTwo + contentThree)))

			userlib.DebugMsg("Checking that aliceLaptop sees expected file data.")
			data, err = aliceLaptop.LoadFile(aliceFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne + contentTwo + contentThree)))

			userlib.DebugMsg("Checking that Bob sees expected file data.")
			data, err = bob.LoadFile(bobFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne + contentTwo + contentThree)))

			userlib.DebugMsg("Getting third instance of Alice - alicePhone.")
			alicePhone, err = client.GetUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			userlib.DebugMsg("Checking that alicePhone sees Alice's changes.")
			data, err = alicePhone.LoadFile(aliceFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne + contentTwo + contentThree)))
		})

		Specify("Basic Test: Testing Revoke Functionality", func() {
			userlib.DebugMsg("Initializing users Alice, Bob, and Charlie.")
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			charles, err = client.InitUser("charles", defaultPassword)
			Expect(err).To(BeNil())

			userlib.DebugMsg("Alice storing file %s with content: %s", aliceFile, contentOne)
			alice.StoreFile(aliceFile, []byte(contentOne))

			userlib.DebugMsg("Alice creating invite for Bob for file %s, and Bob accepting invite under name %s.", aliceFile, bobFile)

			invite, err := alice.CreateInvitation(aliceFile, "bob")
			Expect(err).To(BeNil())

			err = bob.AcceptInvitation("alice", invite, bobFile)
			Expect(err).To(BeNil())

			userlib.DebugMsg("Checking that Alice can still load the file.")
			data, err := alice.LoadFile(aliceFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne)))

			userlib.DebugMsg("Checking that Bob can load the file.")
			data, err = bob.LoadFile(bobFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne)))

			userlib.DebugMsg("Bob creating invite for Charles for file %s, and Charlie accepting invite under name %s.", bobFile, charlesFile)
			invite, err = bob.CreateInvitation(bobFile, "charles")
			Expect(err).To(BeNil())

			err = charles.AcceptInvitation("bob", invite, charlesFile)
			Expect(err).To(BeNil())

			userlib.DebugMsg("Checking that Bob can load the file.")
			data, err = bob.LoadFile(bobFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne)))

			userlib.DebugMsg("Checking that Charles can load the file.")
			data, err = charles.LoadFile(charlesFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne)))

			userlib.DebugMsg("Alice revoking Bob's access from %s.", aliceFile)
			err = alice.RevokeAccess(aliceFile, "bob")
			Expect(err).To(BeNil())

			userlib.DebugMsg("Checking that Alice can still load the file.")
			data, err = alice.LoadFile(aliceFile)
			Expect(err).To(BeNil())
			Expect(data).To(Equal([]byte(contentOne)))

			userlib.DebugMsg("Checking that Bob/Charles lost access to the file.")
			_, err = bob.LoadFile(bobFile)
			Expect(err).ToNot(BeNil())

			_, err = charles.LoadFile(charlesFile)
			Expect(err).ToNot(BeNil())

			userlib.DebugMsg("Checking that the revoked users cannot append to the file.")
			err = bob.AppendToFile(bobFile, []byte(contentTwo))
			Expect(err).ToNot(BeNil())

			err = charles.AppendToFile(charlesFile, []byte(contentTwo))
			Expect(err).ToNot(BeNil())
		})

	})

	// ============================================================
	// User authentication
	// ============================================================
	Describe("User Authentication Tests", func() {

		Specify("InitUser: duplicate username returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			_, err = client.InitUser("alice", "someOtherPassword")
			Expect(err).ToNot(BeNil())
		})

		Specify("InitUser: empty username returns an error", func() {
			_, err = client.InitUser(emptyString, defaultPassword)
			Expect(err).ToNot(BeNil())
		})

		Specify("GetUser: user that was never initialized returns an error", func() {
			_, err = client.GetUser("nobody", defaultPassword)
			Expect(err).ToNot(BeNil())
		})

		Specify("GetUser: wrong password returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			_, err = client.GetUser("alice", "wrongPassword")
			Expect(err).ToNot(BeNil())
		})

		Specify("Usernames are case-sensitive", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			bob, err = client.InitUser("Alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			err = bob.StoreFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())

			expectContent(alice, aliceFile, contentOne)
			expectContent(bob, aliceFile, contentTwo)
		})

		Specify("Empty password is allowed, and different users may share a password", func() {
			alice, err = client.InitUser("alice", emptyString)
			Expect(err).To(BeNil())

			bob, err = client.InitUser("bob", emptyString)
			Expect(err).To(BeNil())

			aliceLaptop, err = client.GetUser("alice", emptyString)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			expectContent(aliceLaptop, aliceFile, contentOne)
		})

		Specify("Very long usernames and passwords work", func() {
			longName := string(repeatByte('u', 1000))
			longPass := string(repeatByte('p', 1000))

			alice, err = client.InitUser(longName, longPass)
			Expect(err).To(BeNil())

			aliceLaptop, err = client.GetUser(longName, longPass)
			Expect(err).To(BeNil())
		})

		Specify("Each user only stores a constant number of keys on Keystore", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			keysAfterInit := len(userlib.KeystoreGetMap())

			err = alice.StoreFile("f1", []byte(contentOne))
			Expect(err).To(BeNil())
			err = alice.StoreFile("f2", []byte(contentTwo))
			Expect(err).To(BeNil())
			err = alice.AppendToFile("f1", []byte(contentThree))
			Expect(err).To(BeNil())
			share(alice, "alice", "f1", bob, "bob", "f1-bob")
			share(alice, "alice", "f2", bob, "bob", "f2-bob")

			Expect(len(userlib.KeystoreGetMap())).To(Equal(keysAfterInit))
		})
	})

	// ============================================================
	// File storage, loading, appending, namespaces, multi-device
	// ============================================================
	Describe("File Operation Tests", func() {

		Specify("StoreFile/LoadFile: empty content and empty filename are allowed", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte{})
			Expect(err).To(BeNil())
			data, err := alice.LoadFile(aliceFile)
			Expect(err).To(BeNil())
			Expect(len(data)).To(Equal(0))

			err = alice.StoreFile(emptyString, []byte(contentOne))
			Expect(err).To(BeNil())
			expectContent(alice, emptyString, contentOne)
		})

		Specify("StoreFile: overwriting a file replaces it, including earlier appends", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			expectContent(alice, aliceFile, contentOne+contentTwo)

			err = alice.StoreFile(aliceFile, []byte(contentThree))
			Expect(err).To(BeNil())
			expectContent(alice, aliceFile, contentThree)

			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			expectContent(alice, aliceFile, contentThree+contentTwo)
		})

		Specify("AppendToFile: appending empty content and many small appends", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			err = alice.AppendToFile(aliceFile, []byte{})
			Expect(err).To(BeNil())
			expectContent(alice, aliceFile, contentOne)

			expected := contentOne
			for i := 0; i < 50; i++ {
				err = alice.AppendToFile(aliceFile, []byte("ab"))
				Expect(err).To(BeNil())
				expected += "ab"
			}
			expectContent(alice, aliceFile, expected)
		})

		Specify("LoadFile: nonexistent file returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			_, err = alice.LoadFile("rubbish.txt")
			Expect(err).ToNot(BeNil())
		})

		Specify("AppendToFile: nonexistent file returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.AppendToFile("rubbish.txt", []byte(contentOne))
			Expect(err).ToNot(BeNil())
		})

		Specify("Namespaces: users with the same filename have independent files", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile("foods.txt", []byte("pancakes"))
			Expect(err).To(BeNil())
			err = bob.StoreFile("foods.txt", []byte("waffles"))
			Expect(err).To(BeNil())

			err = alice.AppendToFile("foods.txt", []byte(" and syrup"))
			Expect(err).To(BeNil())

			expectContent(alice, "foods.txt", "pancakes and syrup")
			expectContent(bob, "foods.txt", "waffles")
		})

		Specify("Namespaces: a file stored by one user is not visible to another", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			_, err = bob.LoadFile(aliceFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("Multiple devices: changes on one device are seen on the others immediately", func() {
			aliceDesktop, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			aliceLaptop, err = client.GetUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			alicePhone, err = client.GetUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			// A file created on one device is visible on the other two.
			err = aliceDesktop.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			expectContent(aliceLaptop, aliceFile, contentOne)
			expectContent(alicePhone, aliceFile, contentOne)

			// Appends from different devices interleave correctly.
			err = alicePhone.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			err = aliceLaptop.AppendToFile(aliceFile, []byte(contentThree))
			Expect(err).To(BeNil())
			expectContent(aliceDesktop, aliceFile, contentOne+contentTwo+contentThree)
			expectContent(alicePhone, aliceFile, contentOne+contentTwo+contentThree)

			// An overwrite on one device replaces the file everywhere.
			err = aliceLaptop.StoreFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			expectContent(aliceDesktop, aliceFile, contentTwo)
			expectContent(alicePhone, aliceFile, contentTwo)

			// A file created on a device after the others logged in is visible to them.
			err = alicePhone.StoreFile(bobFile, []byte(contentThree))
			Expect(err).To(BeNil())
			expectContent(aliceDesktop, bobFile, contentThree)
			expectContent(aliceLaptop, bobFile, contentThree)
		})
	})

	// ============================================================
	// Sharing
	// ============================================================
	Describe("Sharing Tests", func() {

		Specify("Sharing chain: Alice -> Bob -> Charles, everyone can read and write", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())
			charles, err = client.InitUser("charles", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			share(alice, "alice", aliceFile, bob, "bob", bobFile)
			share(bob, "bob", bobFile, charles, "charles", charlesFile)

			// Appends from the deepest recipient are visible to everyone.
			err = charles.AppendToFile(charlesFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			expectContent(alice, aliceFile, contentOne+contentTwo)
			expectContent(bob, bobFile, contentOne+contentTwo)
			expectContent(charles, charlesFile, contentOne+contentTwo)

			// Overwrites from a recipient replace the one shared copy.
			err = bob.StoreFile(bobFile, []byte(contentThree))
			Expect(err).To(BeNil())
			expectContent(alice, aliceFile, contentThree)
			expectContent(charles, charlesFile, contentThree)

			// The owner can still append and everyone sees it.
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			expectContent(bob, bobFile, contentThree+contentTwo)
			expectContent(charles, charlesFile, contentThree+contentTwo)
		})

		Specify("Sharing: recipient's filename is independent of the sender's and does not leak into the sender's namespace", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			share(alice, "alice", aliceFile, bob, "bob", "renamed.txt")

			expectContent(bob, "renamed.txt", contentOne)

			// Bob can store his own, unrelated file under Alice's filename.
			err = bob.StoreFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			expectContent(bob, aliceFile, contentTwo)
			expectContent(alice, aliceFile, contentOne)
		})

		Specify("Sharing works across multiple devices of the sender and receiver", func() {
			aliceDesktop, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			aliceLaptop, err = client.GetUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = aliceDesktop.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			// Bob logs in on a second device after the share.
			share(aliceLaptop, "alice", aliceFile, bob, "bob", bobFile)
			bobPhone, err := client.GetUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			expectContent(bobPhone, bobFile, contentOne)

			err = bobPhone.AppendToFile(bobFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			expectContent(bob, bobFile, contentOne+contentTwo)
			expectContent(aliceDesktop, aliceFile, contentOne+contentTwo)
		})

		Specify("CreateInvitation: nonexistent file returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			_, err = alice.CreateInvitation("rubbish.txt", "bob")
			Expect(err).ToNot(BeNil())
		})

		Specify("CreateInvitation: nonexistent recipient returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			_, err = alice.CreateInvitation(aliceFile, "nobody")
			Expect(err).ToNot(BeNil())
		})

		Specify("AcceptInvitation: filename already in recipient's namespace returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			err = bob.StoreFile(bobFile, []byte(contentTwo))
			Expect(err).To(BeNil())

			invite, err := alice.CreateInvitation(aliceFile, "bob")
			Expect(err).To(BeNil())

			err = bob.AcceptInvitation("alice", invite, bobFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("AcceptInvitation: invitation claimed to be from the wrong sender returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())
			charles, err = client.InitUser("charles", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			invite, err := alice.CreateInvitation(aliceFile, "bob")
			Expect(err).To(BeNil())

			// Bob was told this came from Alice, but claims it came from Charles.
			err = bob.AcceptInvitation("charles", invite, bobFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("The recipient has no access until AcceptInvitation is called", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			_, err = alice.CreateInvitation(aliceFile, "bob")
			Expect(err).To(BeNil())

			_, err = bob.LoadFile(bobFile)
			Expect(err).ToNot(BeNil())
		})
	})

	// ============================================================
	// Revocation
	// ============================================================
	Describe("Revocation Tests", func() {

		Specify("Revoking a subtree removes it entirely and leaves the rest of the tree intact", func() {
			// Tree:  alice -> bob -> (doris -> frank), eve
			//        alice -> charles -> grace
			var doris, eve, frank, grace *client.User

			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())
			charles, err = client.InitUser("charles", defaultPassword)
			Expect(err).To(BeNil())
			doris, err = client.InitUser("doris", defaultPassword)
			Expect(err).To(BeNil())
			eve, err = client.InitUser("eve", defaultPassword)
			Expect(err).To(BeNil())
			frank, err = client.InitUser("frank", defaultPassword)
			Expect(err).To(BeNil())
			grace, err = client.InitUser("grace", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			share(alice, "alice", aliceFile, bob, "bob", "bob.txt")
			share(alice, "alice", aliceFile, charles, "charles", "charles.txt")
			share(bob, "bob", "bob.txt", doris, "doris", "doris.txt")
			share(bob, "bob", "bob.txt", eve, "eve", "eve.txt")
			share(doris, "doris", "doris.txt", frank, "frank", "frank.txt")
			share(charles, "charles", "charles.txt", grace, "grace", "grace.txt")

			err = alice.RevokeAccess(aliceFile, "bob")
			Expect(err).To(BeNil())

			// Non-revoked users keep working without re-accepting anything.
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			err = grace.AppendToFile("grace.txt", []byte(contentThree))
			Expect(err).To(BeNil())

			expectContent(alice, aliceFile, contentOne+contentTwo+contentThree)
			expectContent(charles, "charles.txt", contentOne+contentTwo+contentThree)
			expectContent(grace, "grace.txt", contentOne+contentTwo+contentThree)

			// Charles can still share after the revoke.
			share(charles, "charles", "charles.txt", bob, "bob", "bob-again.txt")

			// Everyone under bob lost access (these error checks come last).
			_, err = bob.LoadFile("bob.txt")
			Expect(err).ToNot(BeNil())
			_, err = doris.LoadFile("doris.txt")
			Expect(err).ToNot(BeNil())
			_, err = eve.LoadFile("eve.txt")
			Expect(err).ToNot(BeNil())
			_, err = frank.LoadFile("frank.txt")
			Expect(err).ToNot(BeNil())
		})

		Specify("Revoked users cannot append, share, or see later updates", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())
			charles, err = client.InitUser("charles", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			share(alice, "alice", aliceFile, bob, "bob", bobFile)

			err = alice.RevokeAccess(aliceFile, "bob")
			Expect(err).To(BeNil())

			// Alice keeps writing after the revoke.
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			err = alice.StoreFile(aliceFile, []byte(contentThree))
			Expect(err).To(BeNil())
			expectContent(alice, aliceFile, contentThree)

			_, err = bob.LoadFile(bobFile)
			Expect(err).ToNot(BeNil())

			err = bob.AppendToFile(bobFile, []byte("sneaky"))
			Expect(err).ToNot(BeNil())

			_, err = bob.CreateInvitation(bobFile, "charles")
			Expect(err).ToNot(BeNil())
		})

		Specify("Revoking before the recipient accepts invalidates the invitation", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			invite, err := alice.CreateInvitation(aliceFile, "bob")
			Expect(err).To(BeNil())

			err = alice.RevokeAccess(aliceFile, "bob")
			Expect(err).To(BeNil())

			err = bob.AcceptInvitation("alice", invite, bobFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("Revoked user cannot read the file via a still-valid invitation held by someone else's chain", func() {
			// Bob is revoked; Charles (shared by Alice directly) must be unaffected.
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())
			charles, err = client.InitUser("charles", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			share(alice, "alice", aliceFile, bob, "bob", bobFile)
			share(alice, "alice", aliceFile, charles, "charles", charlesFile)

			err = alice.RevokeAccess(aliceFile, "bob")
			Expect(err).To(BeNil())

			err = charles.AppendToFile(charlesFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			expectContent(alice, aliceFile, contentOne+contentTwo)
			expectContent(charles, charlesFile, contentOne+contentTwo)

			_, err = bob.LoadFile(bobFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("RevokeAccess: nonexistent file returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.RevokeAccess("rubbish.txt", "bob")
			Expect(err).ToNot(BeNil())
		})

		Specify("RevokeAccess: file not shared with the target returns an error", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			err = alice.RevokeAccess(aliceFile, "bob")
			Expect(err).ToNot(BeNil())
		})
	})

	// ============================================================
	// Security: Datastore adversary
	// ============================================================
	Describe("Security Tests", func() {

		Specify("Datastore never contains plaintext file contents or filenames", func() {
			secretName := "super-secret-filename.txt"
			secretContent := []byte("TOP-SECRET-CONTENT-12345")
			secretAppend := []byte("ANOTHER-SECRET-APPEND-67890")

			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(secretName, secretContent)
			Expect(err).To(BeNil())
			err = alice.AppendToFile(secretName, secretAppend)
			Expect(err).To(BeNil())
			share(alice, "alice", secretName, bob, "bob", "bobs-secret-name.txt")

			for k, v := range userlib.DatastoreGetMap() {
				Expect(containsBytes(v, secretContent)).To(BeFalse())
				Expect(containsBytes(v, secretAppend)).To(BeFalse())
				Expect(containsBytes(v, []byte(secretName))).To(BeFalse())
				Expect(containsBytes(v, []byte("bobs-secret-name.txt"))).To(BeFalse())
				Expect(containsBytes(k[:], []byte(secretName))).To(BeFalse())
				Expect(containsBytes([]byte(k.String()), []byte(secretName))).To(BeFalse())
			}
		})

		Specify("Datastore contents do not reveal the length of a filename", func() {
			// The same operations with a 1-character vs 500-character filename should
			// leave (almost) the same amount of data on Datastore. Small slack covers
			// harmless size jitter such as serialized RSA keys.
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			err = alice.StoreFile("a", []byte(contentOne))
			Expect(err).To(BeNil())
			shortTotal := totalDatastoreBytes()

			userlib.DatastoreClear()
			userlib.KeystoreClear()

			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			err = alice.StoreFile(string(repeatByte('f', 500)), []byte(contentOne))
			Expect(err).To(BeNil())
			longTotal := totalDatastoreBytes()

			diff := longTotal - shortTotal
			if diff < 0 {
				diff = -diff
			}
			Expect(diff).To(BeNumerically("<", 100))
		})

		Specify("Tampering with newly stored file data is detected by LoadFile", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			before := snapshotDatastore()
			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			tamperChanged(before)

			_, err = alice.LoadFile(aliceFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("Deleting newly stored file data is detected by LoadFile", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			before := snapshotDatastore()
			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			deleteChanged(before)

			_, err = alice.LoadFile(aliceFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("Tampering with data written by an append is detected by LoadFile", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			before := snapshotDatastore()
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())

			tamperChanged(before)

			_, err = alice.LoadFile(aliceFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("Tampering with the stored user data is detected by GetUser", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			tamperChanged(map[string]string{})

			_, err = client.GetUser("alice", defaultPassword)
			Expect(err).ToNot(BeNil())
		})

		Specify("Deleting the stored user data makes GetUser fail", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			deleteChanged(map[string]string{})

			_, err = client.GetUser("alice", defaultPassword)
			Expect(err).ToNot(BeNil())
		})

		Specify("Tampering with an invitation is detected by AcceptInvitation", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			before := snapshotDatastore()
			invite, err := alice.CreateInvitation(aliceFile, "bob")
			Expect(err).To(BeNil())

			tamperChanged(before)

			err = bob.AcceptInvitation("alice", invite, bobFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("Tampering with shared-file data is detected by the recipient", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			share(alice, "alice", aliceFile, bob, "bob", bobFile)

			before := snapshotDatastore()
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())

			tamperChanged(before)

			_, err = bob.LoadFile(bobFile)
			Expect(err).ToNot(BeNil())
		})

		Specify("Corrupting any single Datastore entry never yields wrong file contents", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			share(alice, "alice", aliceFile, bob, "bob", bobFile)

			expected := []byte(contentOne + contentTwo)
			forEachTampered(func() {
				data, e := alice.LoadFile(aliceFile)
				if e == nil {
					Expect(data).To(Equal(expected))
				}
				data, e = bob.LoadFile(bobFile)
				if e == nil {
					Expect(data).To(Equal(expected))
				}
			})
		})

		Specify("Deleting any single Datastore entry never yields wrong file contents", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			bob, err = client.InitUser("bob", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())
			err = alice.AppendToFile(aliceFile, []byte(contentTwo))
			Expect(err).To(BeNil())
			share(alice, "alice", aliceFile, bob, "bob", bobFile)

			expected := []byte(contentOne + contentTwo)
			forEachDeleted(func() {
				data, e := alice.LoadFile(aliceFile)
				if e == nil {
					Expect(data).To(Equal(expected))
				}
				data, e = bob.LoadFile(bobFile)
				if e == nil {
					Expect(data).To(Equal(expected))
				}
			})
		})

		Specify("Corrupting any single Datastore entry never lets GetUser return a wrong user", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			err = alice.StoreFile(aliceFile, []byte(contentOne))
			Expect(err).To(BeNil())

			forEachTampered(func() {
				u, e := client.GetUser("alice", defaultPassword)
				if e == nil {
					data, e2 := u.LoadFile(aliceFile)
					if e2 == nil {
						Expect(data).To(Equal([]byte(contentOne)))
					}
				}
			})
		})
	})

	// ============================================================
	// Efficiency: AppendToFile bandwidth
	// ============================================================
	Describe("Efficiency Tests", func() {

		// Allowed difference between two appends that should cost the same bandwidth.
		const slack = 100

		Specify("Append bandwidth does not scale with file size or number of appends", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte("x"))
			Expect(err).To(BeNil())

			firstAppend := measureBandwidth(func() {
				err = alice.AppendToFile(aliceFile, []byte("a"))
			})
			Expect(err).To(BeNil())

			// Many more small appends.
			for i := 0; i < 300; i++ {
				err = alice.AppendToFile(aliceFile, []byte("a"))
				Expect(err).To(BeNil())
			}
			laterAppend := measureBandwidth(func() {
				err = alice.AppendToFile(aliceFile, []byte("a"))
			})
			Expect(err).To(BeNil())
			Expect(laterAppend).To(BeNumerically("<=", firstAppend+slack))

			// A much larger file.
			err = alice.StoreFile(bobFile, repeatByte('z', 200000))
			Expect(err).To(BeNil())
			bigFileAppend := measureBandwidth(func() {
				err = alice.AppendToFile(bobFile, []byte("a"))
			})
			Expect(err).To(BeNil())
			Expect(bigFileAppend).To(BeNumerically("<=", firstAppend+slack))
			Expect(bigFileAppend).To(BeNumerically("<", 20000))
		})

		Specify("Append bandwidth does not scale with the size of the previous append", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())

			err = alice.StoreFile(aliceFile, []byte("x"))
			Expect(err).To(BeNil())
			baseline := measureBandwidth(func() {
				err = alice.AppendToFile(aliceFile, []byte("a"))
			})
			Expect(err).To(BeNil())

			err = alice.AppendToFile(aliceFile, repeatByte('q', 200000))
			Expect(err).To(BeNil())

			afterHuge := measureBandwidth(func() {
				err = alice.AppendToFile(aliceFile, []byte("a"))
			})
			Expect(err).To(BeNil())
			Expect(afterHuge).To(BeNumerically("<=", baseline+slack))
		})

		Specify("Append bandwidth does not scale with filename or username length", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			err = alice.StoreFile("a", []byte("x"))
			Expect(err).To(BeNil())
			shortNames := measureBandwidth(func() {
				err = alice.AppendToFile("a", []byte("a"))
			})
			Expect(err).To(BeNil())

			longFile := string(repeatByte('f', 2000))
			err = alice.StoreFile(longFile, []byte("x"))
			Expect(err).To(BeNil())
			longFilename := measureBandwidth(func() {
				err = alice.AppendToFile(longFile, []byte("a"))
			})
			Expect(err).To(BeNil())
			Expect(longFilename).To(BeNumerically("<=", shortNames+slack))

			longUser, err := client.InitUser(string(repeatByte('u', 2000)), defaultPassword)
			Expect(err).To(BeNil())
			err = longUser.StoreFile("a", []byte("x"))
			Expect(err).To(BeNil())
			longUsername := measureBandwidth(func() {
				err = longUser.AppendToFile("a", []byte("a"))
			})
			Expect(err).To(BeNil())
			Expect(longUsername).To(BeNumerically("<=", shortNames+slack))
		})

		Specify("Append bandwidth does not scale with the number of users the file is shared with", func() {
			alice, err = client.InitUser("alice", defaultPassword)
			Expect(err).To(BeNil())
			err = alice.StoreFile(aliceFile, []byte("x"))
			Expect(err).To(BeNil())

			unshared := measureBandwidth(func() {
				err = alice.AppendToFile(aliceFile, []byte("a"))
			})
			Expect(err).To(BeNil())

			names := []string{"u1", "u2", "u3", "u4", "u5", "u6"}
			for _, name := range names {
				u, e := client.InitUser(name, defaultPassword)
				Expect(e).To(BeNil())
				share(alice, "alice", aliceFile, u, name, "shared.txt")
			}

			shared := measureBandwidth(func() {
				err = alice.AppendToFile(aliceFile, []byte("a"))
			})
			Expect(err).To(BeNil())
			Expect(shared).To(BeNumerically("<=", unshared+slack))
		})
	})
})
