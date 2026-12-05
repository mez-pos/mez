package macsvc

import (
	"fmt"
	"strconv"
	"strings"
)

// The ids a new account and its group are given from: below 500, where
// macOS keeps the accounts nobody signs in to and the login window lists
// none of them. The highest free one is taken, since Apple gives the
// accounts a new macOS brings from the low end: an installer whose accounts
// began at 301 lost them to macOS 15 (Nix's, by its own account, 2024).
const (
	firstID = 400
	lastID  = 499
)

// realName is what the account and its group are called where a person
// sees them, in Users & Groups and in a file's owner.
const realName = "mez point of sale"

// ids is what one dscl list says: each record's id, where it has one, and
// every id any record has.
type ids struct {
	of    map[string]int
	taken map[int]bool
}

// list reads dscl's list of the records in dir with the attribute key: a
// line a record, its name and its value.
func (s *Service) list(dir, key string) (ids, error) {
	r, err := s.mac.run(dscl, ".", "-list", dir, key)
	if err == nil && r.code != 0 {
		err = r.failed("dscl -list " + dir)
	}
	if err != nil {
		return ids{}, fmt.Errorf("reading the Mac's accounts: %w", err)
	}
	return parseList(r.output), nil
}

// parseList reads a dscl list. A record with no value, or with more than
// one, is not given an id; every number on any line is taken all the same.
func parseList(out string) ids {
	l := ids{of: map[string]int{}, taken: map[int]bool{}}
	for line := range strings.Lines(out) {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		for _, v := range fields[1:] {
			if id, err := strconv.Atoi(v); err == nil {
				l.taken[id] = true
			}
		}
		if id, err := strconv.Atoi(fields[1]); err == nil && len(fields) == 2 {
			l.of[fields[0]] = id
		}
	}
	return l
}

// freeID is the id a new account or group is given: the highest from
// firstID to lastID that no account and no group has.
func freeID(users, groups ids) (int, error) {
	for id := lastID; id >= firstID; id-- {
		if !users.taken[id] && !groups.taken[id] {
			return id, nil
		}
	}
	return 0, fmt.Errorf("no id from %d to %d is free for the account %s: each is another account's or group's", firstID, lastID, Account)
}

// account answers Account's user and group ids, making its group and then
// the account when they are not there. One already there is used as it is:
// made by an earlier install, it owns the venue's data, and an account made
// again under a new id would leave every file of it to an id nobody has.
func (s *Service) account() (uid, gid int, err error) {
	users, err := s.list("/Users", "UniqueID")
	if err != nil {
		return 0, 0, err
	}
	if uid, ok := users.of[Account]; ok {
		return s.existing(uid)
	}

	groups, err := s.list("/Groups", "PrimaryGroupID")
	if err != nil {
		return 0, 0, err
	}
	gid, ok := groups.of[Account]
	if !ok {
		if gid, err = freeID(users, groups); err != nil {
			return 0, 0, err
		}
		err := s.create("/Groups/"+Account,
			"PrimaryGroupID", strconv.Itoa(gid),
			"RealName", realName,
			"Password", "*")
		if err != nil {
			return 0, 0, err
		}
	}
	// The account's id is its group's where that is free, as macOS's own
	// are, and the next free one where not.
	uid = gid
	if users.taken[uid] {
		if uid, err = freeID(users, groups); err != nil {
			return 0, 0, err
		}
	}
	// Its group first: a record left half made by a failure here has no
	// UniqueID, is not taken for the account at the next install, and is
	// made whole by it.
	err = s.create("/Users/"+Account,
		"PrimaryGroupID", strconv.Itoa(gid),
		"UniqueID", strconv.Itoa(uid),
		"UserShell", "/usr/bin/false",
		"NFSHomeDirectory", "/var/empty",
		"RealName", realName,
		"Password", "*",
		"IsHidden", "1")
	if err != nil {
		return 0, 0, err
	}
	return uid, gid, nil
}

// existing answers the group of the account already there with uid.
func (s *Service) existing(uid int) (int, int, error) {
	primary, err := s.list("/Users", "PrimaryGroupID")
	if err != nil {
		return 0, 0, err
	}
	gid, ok := primary.of[Account]
	if !ok {
		return 0, 0, fmt.Errorf("the account %s is there with no group: remove it with sudo dscl . -delete /Users/%s and install again", Account, Account)
	}
	return uid, gid, nil
}

// create makes the record at path and gives it each attribute and value in
// pairs, one dscl a step, as dscl takes them.
func (s *Service) create(path string, pairs ...string) error {
	steps := [][]string{{".", "-create", path}}
	for i := 0; i+1 < len(pairs); i += 2 {
		steps = append(steps, []string{".", "-create", path, pairs[i], pairs[i+1]})
	}
	for _, args := range steps {
		r, err := s.mac.run(dscl, args...)
		if err == nil && r.code != 0 {
			err = r.failed("dscl -create " + path)
		}
		if err != nil {
			return fmt.Errorf("making %s: %w", path, err)
		}
	}
	return nil
}
