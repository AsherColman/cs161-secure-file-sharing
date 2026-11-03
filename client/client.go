package client

// CS 161 Project 2

// Only the following imports are allowed! ANY additional imports
// may break the autograder!
// - bytes
// - encoding/hex
// - encoding/json
// - errors
// - fmt
// - github.com/cs161-staff/project2-userlib
// - github.com/google/uuid
// - strconv
// - strings

import (
	"encoding/json"

	userlib "github.com/cs161-staff/project2-userlib"
	"github.com/google/uuid"

	_ "strings"

	"fmt"

	"errors"

	_ "strconv"
)

// ============================================================
// Data structures
// ============================================================

// User is the per-login object. Only the exported fields are stored on
// Datastore (sealed with the user's root key). rootKey is recomputed from the
// password at login and never stored.
type User struct {
	Username  string
	PKEDecKey userlib.PKEDecKey
	DSSignKey userlib.DSSignKey

	rootKey []byte
}

// FileRef is an entry in a user's personal file namespace.
// Owners hold the header pointer and file key directly; everyone else holds a
// pointer to an AccessNode that the owner can delete (this is what revocation uses).
type FileRef struct {
	NameTag    []byte // fixed-size hash of the filename (binds the entry to its name without leaking its length)
	IsOwner    bool
	HeaderUUID uuid.UUID
	FileKey    []byte
	NodeUUID   uuid.UUID
	NodeKey    []byte
}

// ChildEntry records the AccessNode created for one directly-shared user.
type ChildEntry struct {
	NodeUUID uuid.UUID
	NodeKey  []byte
}

// ChildList (owner only) maps each directly-shared recipient to their AccessNode.
// It is stored separately from FileRef so that appends never download it.
type ChildList struct {
	NameTag  []byte
	Children map[string]ChildEntry
}

// AccessNode lets everyone in one shared subtree locate the file.
type AccessNode struct {
	HeaderUUID uuid.UUID
	FileKey    []byte
}

// FileHeader stores how many blocks the file currently has.
type FileHeader struct {
	Count int
}

// FileBlock is one chunk of file content (one block per store/append).
type FileBlock struct {
	Index   int
	Content []byte
}

// Invitation is what CreateInvitation stores and returns the UUID of.
type Invitation struct {
	Ct  []byte
	Sig []byte
}

type invitePayload struct {
	NodeUUID uuid.UUID
	NodeKey  []byte
}

// sealed is the on-disk format of authenticated encryption (encrypt-then-MAC).
type sealed struct {
	Ct  []byte
	Tag []byte
}

// hybridBlob is the on-disk format of hybrid public-key encryption.
type hybridBlob struct {
	EncKey []byte
	Body   []byte
}

// ============================================================
// Crypto / storage helpers
// ============================================================

// subKey derives a 16-byte key from a 16-byte key and a purpose string.
func subKey(key []byte, purpose string) ([]byte, error) {
	k, err := userlib.HashKDF(key, []byte(purpose))
	if err != nil {
		return nil, err
	}
	return k[:16], nil
}

// uuidFrom deterministically derives a UUID from a 16-byte key and a purpose string.
func uuidFrom(key []byte, purpose string) (uuid.UUID, error) {
	k, err := userlib.HashKDF(key, []byte(purpose))
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.FromBytes(k[:16])
}

// encThenMAC encrypts plaintext and MACs the ciphertext, using separate keys
// derived from srcKey (which must be 16 bytes).
func encThenMAC(srcKey []byte, plaintext []byte) ([]byte, error) {
	encKey, err := subKey(srcKey, "enc")
	if err != nil {
		return nil, err
	}
	macKey, err := subKey(srcKey, "mac")
	if err != nil {
		return nil, err
	}
	ct := userlib.SymEnc(encKey, userlib.RandomBytes(16), plaintext)
	tag, err := userlib.HMACEval(macKey, ct)
	if err != nil {
		return nil, err
	}
	return json.Marshal(sealed{Ct: ct, Tag: tag})
}

// verifyThenDec checks the MAC before decrypting. Any failure returns an error.
func verifyThenDec(srcKey []byte, data []byte) ([]byte, error) {
	var s sealed
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	encKey, err := subKey(srcKey, "enc")
	if err != nil {
		return nil, err
	}
	macKey, err := subKey(srcKey, "mac")
	if err != nil {
		return nil, err
	}
	tag, err := userlib.HMACEval(macKey, s.Ct)
	if err != nil {
		return nil, err
	}
	if !userlib.HMACEqual(tag, s.Tag) {
		return nil, errors.New("integrity check failed")
	}
	if len(s.Ct) < userlib.AESBlockSizeBytes {
		return nil, errors.New("ciphertext too short")
	}
	return userlib.SymDec(encKey, s.Ct), nil
}

// putSealed marshals v, seals it under key, and stores it at id.
func putSealed(id uuid.UUID, key []byte, v interface{}) error {
	plain, err := json.Marshal(v)
	if err != nil {
		return err
	}
	blob, err := encThenMAC(key, plain)
	if err != nil {
		return err
	}
	userlib.DatastoreSet(id, blob)
	return nil
}

// getSealed fetches id, verifies and decrypts it under key, and unmarshals into out.
func getSealed(id uuid.UUID, key []byte, out interface{}) error {
	blob, ok := userlib.DatastoreGet(id)
	if !ok {
		return errors.New("data not found")
	}
	plain, err := verifyThenDec(key, blob)
	if err != nil {
		return err
	}
	return json.Unmarshal(plain, out)
}

// hybridEnc encrypts data of any length to a public key.
func hybridEnc(pk userlib.PKEEncKey, data []byte) ([]byte, error) {
	symKey := userlib.RandomBytes(16)
	encKey, err := userlib.PKEEnc(pk, symKey)
	if err != nil {
		return nil, err
	}
	body, err := encThenMAC(symKey, data)
	if err != nil {
		return nil, err
	}
	return json.Marshal(hybridBlob{EncKey: encKey, Body: body})
}

// hybridDec reverses hybridEnc.
func hybridDec(sk userlib.PKEDecKey, data []byte) ([]byte, error) {
	var hb hybridBlob
	if err := json.Unmarshal(data, &hb); err != nil {
		return nil, err
	}
	symKey, err := userlib.PKEDec(sk, hb.EncKey)
	if err != nil {
		return nil, err
	}
	if len(symKey) != 16 {
		return nil, errors.New("bad symmetric key length")
	}
	return verifyThenDec(symKey, hb.Body)
}

// ---- file-level helpers ----

func blockUUID(fileKey []byte, i int) (uuid.UUID, error) {
	return uuidFrom(fileKey, fmt.Sprintf("block/%d", i))
}

func writeBlock(fileKey []byte, i int, content []byte) error {
	id, err := blockUUID(fileKey, i)
	if err != nil {
		return err
	}
	key, err := subKey(fileKey, "block-key")
	if err != nil {
		return err
	}
	return putSealed(id, key, FileBlock{Index: i, Content: content})
}

func readBlock(fileKey []byte, i int) ([]byte, error) {
	id, err := blockUUID(fileKey, i)
	if err != nil {
		return nil, err
	}
	key, err := subKey(fileKey, "block-key")
	if err != nil {
		return nil, err
	}
	var b FileBlock
	if err := getSealed(id, key, &b); err != nil {
		return nil, err
	}
	if b.Index != i {
		return nil, errors.New("block index mismatch")
	}
	return b.Content, nil
}

func writeHeader(headerUUID uuid.UUID, fileKey []byte, count int) error {
	key, err := subKey(fileKey, "header-key")
	if err != nil {
		return err
	}
	return putSealed(headerUUID, key, FileHeader{Count: count})
}

func readHeader(headerUUID uuid.UUID, fileKey []byte) (int, error) {
	key, err := subKey(fileKey, "header-key")
	if err != nil {
		return 0, err
	}
	var h FileHeader
	if err := getSealed(headerUUID, key, &h); err != nil {
		return 0, err
	}
	if h.Count < 1 {
		return 0, errors.New("invalid header")
	}
	return h.Count, nil
}

// nameTag is a fixed-size tag of a filename. It lives inside sealed structs so a
// swapped entry is detected, while its size does not depend on the filename length.
func nameTag(filename string) []byte {
	return userlib.Hash([]byte("name/" + filename))
}

// ---- per-user helpers ----

func (u *User) refUUID(filename string) (uuid.UUID, error) {
	return uuidFrom(u.rootKey, "fileref/"+filename)
}

func (u *User) loadRef(filename string) (FileRef, error) {
	var ref FileRef
	id, err := u.refUUID(filename)
	if err != nil {
		return ref, err
	}
	key, err := subKey(u.rootKey, "fileref-key")
	if err != nil {
		return ref, err
	}
	if err := getSealed(id, key, &ref); err != nil {
		return ref, err
	}
	if !userlib.HMACEqual(ref.NameTag, nameTag(filename)) {
		return ref, errors.New("file reference mismatch")
	}
	return ref, nil
}

func (u *User) saveRef(filename string, ref FileRef) error {
	ref.NameTag = nameTag(filename)
	id, err := u.refUUID(filename)
	if err != nil {
		return err
	}
	key, err := subKey(u.rootKey, "fileref-key")
	if err != nil {
		return err
	}
	return putSealed(id, key, ref)
}

func (u *User) childListUUID(filename string) (uuid.UUID, error) {
	return uuidFrom(u.rootKey, "children/"+filename)
}

func (u *User) loadChildList(filename string) (ChildList, error) {
	var cl ChildList
	id, err := u.childListUUID(filename)
	if err != nil {
		return cl, err
	}
	key, err := subKey(u.rootKey, "children-key")
	if err != nil {
		return cl, err
	}
	if err := getSealed(id, key, &cl); err != nil {
		return cl, err
	}
	if !userlib.HMACEqual(cl.NameTag, nameTag(filename)) {
		return cl, errors.New("child list mismatch")
	}
	if cl.Children == nil {
		cl.Children = map[string]ChildEntry{}
	}
	return cl, nil
}

func (u *User) saveChildList(filename string, cl ChildList) error {
	cl.NameTag = nameTag(filename)
	id, err := u.childListUUID(filename)
	if err != nil {
		return err
	}
	key, err := subKey(u.rootKey, "children-key")
	if err != nil {
		return err
	}
	return putSealed(id, key, cl)
}

// resolve returns the caller's FileRef plus the file's current header UUID and
// file key. For non-owners this goes through the AccessNode, so a deleted or
// tampered node (e.g. after revocation) produces an error.
func (u *User) resolve(filename string) (FileRef, uuid.UUID, []byte, error) {
	ref, err := u.loadRef(filename)
	if err != nil {
		return ref, uuid.Nil, nil, err
	}
	if ref.IsOwner {
		return ref, ref.HeaderUUID, ref.FileKey, nil
	}
	var node AccessNode
	if err := getSealed(ref.NodeUUID, ref.NodeKey, &node); err != nil {
		return ref, uuid.Nil, nil, err
	}
	return ref, node.HeaderUUID, node.FileKey, nil
}

// ============================================================
// User authentication
// ============================================================

func userUUID(username string) (uuid.UUID, error) {
	return uuid.FromBytes(userlib.Hash([]byte("user/" + username))[:16])
}

func InitUser(username string, password string) (userdataptr *User, err error) {
	if username == "" {
		return nil, errors.New("empty username")
	}
	if _, ok := userlib.KeystoreGet("pke:" + username); ok {
		return nil, errors.New("username already exists")
	}
	id, err := userUUID(username)
	if err != nil {
		return nil, err
	}
	if _, ok := userlib.DatastoreGet(id); ok {
		return nil, errors.New("username already exists")
	}

	pke, pkd, err := userlib.PKEKeyGen()
	if err != nil {
		return nil, err
	}
	dsk, dsv, err := userlib.DSKeyGen()
	if err != nil {
		return nil, err
	}
	if err := userlib.KeystoreSet("pke:"+username, pke); err != nil {
		return nil, err
	}
	if err := userlib.KeystoreSet("ds:"+username, dsv); err != nil {
		return nil, err
	}

	var userdata User
	userdata.Username = username
	userdata.PKEDecKey = pkd
	userdata.DSSignKey = dsk
	userdata.rootKey = userlib.Argon2Key([]byte(password), []byte(username), 16)

	if err := putSealed(id, userdata.rootKey, &userdata); err != nil {
		return nil, err
	}
	return &userdata, nil
}

func GetUser(username string, password string) (userdataptr *User, err error) {
	if username == "" {
		return nil, errors.New("empty username")
	}
	id, err := userUUID(username)
	if err != nil {
		return nil, err
	}
	rootKey := userlib.Argon2Key([]byte(password), []byte(username), 16)

	var userdata User
	if err := getSealed(id, rootKey, &userdata); err != nil {
		return nil, err
	}
	if userdata.Username != username {
		return nil, errors.New("user data mismatch")
	}
	userdata.rootKey = rootKey
	return &userdata, nil
}

// ============================================================
// File operations
// ============================================================

func (userdata *User) StoreFile(filename string, content []byte) (err error) {
	refID, err := userdata.refUUID(filename)
	if err != nil {
		return err
	}

	if _, exists := userlib.DatastoreGet(refID); !exists {
		// New file: this user becomes the owner.
		fileKey := userlib.RandomBytes(16)
		headerUUID := uuid.New()
		if err := writeBlock(fileKey, 0, content); err != nil {
			return err
		}
		if err := writeHeader(headerUUID, fileKey, 1); err != nil {
			return err
		}
		ref := FileRef{IsOwner: true, HeaderUUID: headerUUID, FileKey: fileKey}
		if err := userdata.saveRef(filename, ref); err != nil {
			return err
		}
		return userdata.saveChildList(filename, ChildList{Children: map[string]ChildEntry{}})
	}

	// Existing file: overwrite in place, so every user with access sees it.
	_, headerUUID, fileKey, err := userdata.resolve(filename)
	if err != nil {
		return err
	}
	count, err := readHeader(headerUUID, fileKey)
	if err != nil {
		return err
	}
	for i := 1; i < count; i++ {
		id, err := blockUUID(fileKey, i)
		if err != nil {
			return err
		}
		userlib.DatastoreDelete(id)
	}
	if err := writeBlock(fileKey, 0, content); err != nil {
		return err
	}
	return writeHeader(headerUUID, fileKey, 1)
}

func (userdata *User) AppendToFile(filename string, content []byte) error {
	_, headerUUID, fileKey, err := userdata.resolve(filename)
	if err != nil {
		return err
	}
	count, err := readHeader(headerUUID, fileKey)
	if err != nil {
		return err
	}
	if err := writeBlock(fileKey, count, content); err != nil {
		return err
	}
	return writeHeader(headerUUID, fileKey, count+1)
}

func (userdata *User) LoadFile(filename string) (content []byte, err error) {
	_, headerUUID, fileKey, err := userdata.resolve(filename)
	if err != nil {
		return nil, err
	}
	count, err := readHeader(headerUUID, fileKey)
	if err != nil {
		return nil, err
	}
	content = []byte{}
	for i := 0; i < count; i++ {
		block, err := readBlock(fileKey, i)
		if err != nil {
			return nil, err
		}
		content = append(content, block...)
	}
	return content, nil
}

// ============================================================
// Sharing and revocation
// ============================================================

func (userdata *User) CreateInvitation(filename string, recipientUsername string) (
	invitationPtr uuid.UUID, err error) {
	// resolve also fails for a revoked user, so they cannot share.
	ref, _, _, err := userdata.resolve(filename)
	if err != nil {
		return uuid.Nil, err
	}
	recipientPK, ok := userlib.KeystoreGet("pke:" + recipientUsername)
	if !ok {
		return uuid.Nil, errors.New("recipient does not exist")
	}

	var entry ChildEntry
	if ref.IsOwner {
		// Owner: make a fresh AccessNode for this recipient and record it.
		cl, err := userdata.loadChildList(filename)
		if err != nil {
			return uuid.Nil, err
		}
		fileKey := ref.FileKey
		entry = ChildEntry{NodeUUID: uuid.New(), NodeKey: userlib.RandomBytes(16)}
		node := AccessNode{HeaderUUID: ref.HeaderUUID, FileKey: fileKey}
		if err := putSealed(entry.NodeUUID, entry.NodeKey, node); err != nil {
			return uuid.Nil, err
		}
		cl.Children[recipientUsername] = entry
		if err := userdata.saveChildList(filename, cl); err != nil {
			return uuid.Nil, err
		}
	} else {
		// Non-owner: the whole subtree shares the node they were given.
		entry = ChildEntry{NodeUUID: ref.NodeUUID, NodeKey: ref.NodeKey}
	}

	payload, err := json.Marshal(invitePayload{NodeUUID: entry.NodeUUID, NodeKey: entry.NodeKey})
	if err != nil {
		return uuid.Nil, err
	}
	ct, err := hybridEnc(recipientPK, payload)
	if err != nil {
		return uuid.Nil, err
	}
	sig, err := userlib.DSSign(userdata.DSSignKey, ct)
	if err != nil {
		return uuid.Nil, err
	}
	blob, err := json.Marshal(Invitation{Ct: ct, Sig: sig})
	if err != nil {
		return uuid.Nil, err
	}
	invitationPtr = uuid.New()
	userlib.DatastoreSet(invitationPtr, blob)
	return invitationPtr, nil
}

func (userdata *User) AcceptInvitation(senderUsername string, invitationPtr uuid.UUID, filename string) error {
	refID, err := userdata.refUUID(filename)
	if err != nil {
		return err
	}
	if _, exists := userlib.DatastoreGet(refID); exists {
		return errors.New("filename already in use")
	}

	senderVK, ok := userlib.KeystoreGet("ds:" + senderUsername)
	if !ok {
		return errors.New("sender does not exist")
	}
	blob, ok := userlib.DatastoreGet(invitationPtr)
	if !ok {
		return errors.New("invitation not found")
	}
	var inv Invitation
	if err := json.Unmarshal(blob, &inv); err != nil {
		return err
	}
	if err := userlib.DSVerify(senderVK, inv.Ct, inv.Sig); err != nil {
		return err
	}
	plain, err := hybridDec(userdata.PKEDecKey, inv.Ct)
	if err != nil {
		return err
	}
	var payload invitePayload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return err
	}

	// The node must still exist and verify (it is deleted if access was revoked).
	var node AccessNode
	if err := getSealed(payload.NodeUUID, payload.NodeKey, &node); err != nil {
		return err
	}

	return userdata.saveRef(filename, FileRef{
		IsOwner:  false,
		NodeUUID: payload.NodeUUID,
		NodeKey:  payload.NodeKey,
	})
}

func (userdata *User) RevokeAccess(filename string, recipientUsername string) error {
	ref, err := userdata.loadRef(filename)
	if err != nil {
		return err
	}
	if !ref.IsOwner {
		return errors.New("only the owner can revoke access")
	}
	cl, err := userdata.loadChildList(filename)
	if err != nil {
		return err
	}
	target, ok := cl.Children[recipientUsername]
	if !ok {
		return errors.New("file is not shared with that user")
	}

	// 1. Cut the target (and everyone below them) off by deleting their node.
	userlib.DatastoreDelete(target.NodeUUID)
	delete(cl.Children, recipientUsername)

	// 2. Move the file to a brand-new header and key.
	count, err := readHeader(ref.HeaderUUID, ref.FileKey)
	if err != nil {
		return err
	}
	contents := make([][]byte, count)
	for i := 0; i < count; i++ {
		contents[i], err = readBlock(ref.FileKey, i)
		if err != nil {
			return err
		}
	}
	newKey := userlib.RandomBytes(16)
	newHeader := uuid.New()
	for i := 0; i < count; i++ {
		if err := writeBlock(newKey, i, contents[i]); err != nil {
			return err
		}
	}
	if err := writeHeader(newHeader, newKey, count); err != nil {
		return err
	}

	// 3. Delete the old copy, which revoked users know the keys and UUIDs of.
	for i := 0; i < count; i++ {
		id, err := blockUUID(ref.FileKey, i)
		if err != nil {
			return err
		}
		userlib.DatastoreDelete(id)
	}
	userlib.DatastoreDelete(ref.HeaderUUID)

	// 4. Point the owner and every remaining child at the new copy.
	ref.HeaderUUID = newHeader
	ref.FileKey = newKey
	if err := userdata.saveRef(filename, ref); err != nil {
		return err
	}
	for _, child := range cl.Children {
		node := AccessNode{HeaderUUID: newHeader, FileKey: newKey}
		if err := putSealed(child.NodeUUID, child.NodeKey, node); err != nil {
			return err
		}
	}
	return userdata.saveChildList(filename, cl)
}
