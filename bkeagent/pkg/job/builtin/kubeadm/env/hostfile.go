package env

import (
	"bufio"
	"io"
	"net"
	"os"
	"strings"

	"github.com/pkg/errors"

	"gopkg.openfuyao.cn/bkeagent/utils/log"
)

// HostsFile Represents a hosts file. Records match a single line in the file.
type HostsFile struct {
	records []*Record
	changed bool
}

// Records returns an array of all entries in the hostsfile.
func (h *HostsFile) Records() []*Record {
	return h.records
}

// Record a single line in the hosts file
type Record struct {
	IpAddress net.IPAddr
	Hostnames map[string]bool
	comment   string
	isBlank   bool
}

// NewHostsFile creates a new HostsFile struct.
func NewHostsFile(path string) (*HostsFile, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0664)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to open host file %s", path)
	}
	defer f.Close()

	h := &HostsFile{}

	return h.ParseHostsFileFrom(f)
}

// MatchProtocols returns true if a and b are not both ipv4 addresses
func MatchProtocols(a, b net.IP) bool {
	return (a.To4() == nil && b.To4() == nil) || (a.To4() != nil && b.To4() != nil)
}

// Set add a record to the list. If the hostname is present with a different IP
// address, it will be reassigned. If the record is already present with the
// same hostname/IP address data, it will not be added again.
func (h *HostsFile) Set(ipa *net.IPAddr, hostname string) {
	addKey := true
	for i, record := range h.records {
		if record.comment != "" || record.isBlank {
			continue
		}
		// almost  record.Hostnames only have one hostname, exclude localhost
		sameIp := record.IpAddress.IP.Equal(ipa.IP)
		_, ok := record.Hostnames[hostname]

		if sameIp {
			if ok {
				// already exists ,no need to set again
				addKey = false
				break
			} else {
				record.Hostnames[hostname] = true
				addKey = false
				break
			}
		}

		if ok && MatchProtocols(record.IpAddress.IP, ipa.IP) {
			delete(record.Hostnames, hostname)
			if len(record.Hostnames) == 0 {
				// delete the record
				h.records = append(h.records[:i], h.records[i+1:]...)
			}
			addKey = true
		}

	}

	h.changed = addKey
	if addKey {
		nr := &Record{
			IpAddress: *ipa,
			Hostnames: map[string]bool{hostname: true},
		}
		h.records = append(h.records, nr)
	}
}

// Remove all references to hostname from the file. Returns false if the
// record was not found in the file.
func (h *HostsFile) Remove(hostname string) (found bool) {
	for i := len(h.records) - 1; i >= 0; i-- {
		record := h.records[i]
		if _, ok := record.Hostnames[hostname]; ok {
			delete(record.Hostnames, hostname)
			if len(record.Hostnames) == 0 {
				// delete the record
				if i == len(h.records)-1 {
					h.records = h.records[:len(h.records)-1]
				} else {
					h.records = append(h.records[:i], h.records[i+1:]...)
				}
			}
			found = true
		}
	}
	return
}

// ParseHostsFileFrom parse the raw text of a hostsfile into a HostsFile struct. If a line
// contains both an IP address and a comment, the comment will be lost.
func (h *HostsFile) ParseHostsFileFrom(rdr io.Reader) (*HostsFile, error) {
	scanner := bufio.NewScanner(rdr)
	for scanner.Scan() {
		rawLine := scanner.Text()
		line := strings.TrimSpace(rawLine)
		r := new(Record)
		if len(line) == 0 {
			r.isBlank = true
		} else if line[0] == '#' {
			// comment line or blank line: skip it.
			r.comment = line
		} else {
			vals := strings.Fields(line)
			if len(vals) <= 1 {
				log.Warnf("invalid hostsfile entry: %q, will be ignored", rawLine)
				continue
			}
			ip, err := net.ResolveIPAddr("ip", vals[0])
			if err != nil {
				return nil, err
			}
			r.IpAddress = *ip
			r.Hostnames = map[string]bool{}
			for i := 1; i < len(vals); i++ {
				name := vals[i]
				if len(name) > 0 && name[0] == '#' {
					// beginning of a comment. rest of the line is bunk
					break
				}
				r.Hostnames[name] = true
			}
		}
		h.records = append(h.records, r)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return h, nil
}

// WriteHostsFileTo write the host info to the hosts file.
func (h *HostsFile) WriteHostsFileTo(path string) error {
	w, err := os.Create(path)
	if err != nil {
		return errors.Wrapf(err, "failed to create hosts file %s", path)
	}

	for _, record := range h.records {
		var toWrite string
		if record.isBlank {
			toWrite = ""
		} else if len(record.comment) > 0 {
			toWrite = record.comment
		} else {
			out := make([]string, len(record.Hostnames))
			i := 0
			for name := range record.Hostnames {
				out[i] = name
				i++
			}
			out = append([]string{record.IpAddress.String()}, out...)
			toWrite = strings.Join(out, " ")
		}
		toWrite += "\n"
		if _, err := w.Write([]byte(toWrite)); err != nil {
			return errors.Wrapf(err, "write hosts info failed")
		}
	}
	return nil
}
