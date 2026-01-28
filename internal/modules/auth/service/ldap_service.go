package service

import (
	"crypto/tls"
	"fmt"
	"time"

	"microservice/internal/modules/auth/dto"

	"github.com/go-ldap/ldap/v3"
)

// LDAPConfig represents LDAP connection configuration
type LDAPConfig struct {
	Server   string
	Port     int
	BaseDN   string
	UseSSL   bool
	IDFormat string // "uid" for LDAP, "CN" for Active Directory
}

// LDAPService provides LDAP connectivity and authentication
type LDAPService interface {
	Authenticate(username, password string) (*dto.UserInfo, error)
}

// DefaultLDAPService implements LDAPService
type DefaultLDAPService struct {
	config *LDAPConfig
}

// NewLDAPService creates a new LDAP service
func NewLDAPService(config *LDAPConfig) LDAPService {
	return &DefaultLDAPService{
		config: config,
	}
}

// Connect establishes a connection to the LDAP server
func (s *DefaultLDAPService) connect() (*ldap.Conn, error) {
	var l *ldap.Conn
	var err error

	// สร้าง URL สำหรับการเชื่อมต่อ
	var url string
	if s.config.UseSSL {
		url = fmt.Sprintf("ldaps://%s:%d", s.config.Server, s.config.Port)
	} else {
		url = fmt.Sprintf("ldap://%s:%d", s.config.Server, s.config.Port)
	}

	if s.config.UseSSL {
		// Create a secure connection (LDAPS)
		l, err = ldap.DialURL(url, ldap.DialWithTLSConfig(&tls.Config{
			InsecureSkipVerify: true, // WARNING: Not recommended for production
		}))
	} else {
		// สำหรับการเชื่อมต่อแบบธรรมดา
		l, err = ldap.DialURL(url)
	}

	if err != nil {
		return nil, err
	}

	// Set a timeout for LDAP operations
	l.SetTimeout(10 * time.Second)

	return l, nil
}

// Authenticate performs user authentication against LDAP
func (s *DefaultLDAPService) Authenticate(username, password string) (*dto.UserInfo, error) {
	// Create a new LDAP connection
	l, err := s.connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to LDAP server: %v", err)
	}
	defer l.Close()

	// Construct the user DN based on ID format
	userDN := fmt.Sprintf("uid=%s,%s", username, s.config.BaseDN)

	fmt.Printf("Trying to bind with DN: %s and password: %s\n", userDN, password)

	fmt.Printf("Attempting to bind with DN: %s", userDN)
	// Try to bind (login) with the provided credentials
	err = l.Bind(userDN, password)
	if err != nil {
		fmt.Printf("LDAP bind failed: %v\n", err)
		return nil, fmt.Errorf("authentication failed: %v", err)
	}

	// Get user information
	userInfo, err := s.getUserInfo(l, username)
	if err != nil {
		// If we can't get user info, still return a basic user object since auth was successful
		return &dto.UserInfo{
			Username: username,
			FullName: username,
			Email:    fmt.Sprintf("%s@example.com", username),
			Groups:   []string{"users"},
		}, nil
	}

	return userInfo, nil
}

// getUserInfo fetches user information from LDAP
func (s *DefaultLDAPService) getUserInfo(l *ldap.Conn, username string) (*dto.UserInfo, error) {
	// Create search filter based on ID format
	var filter string
	if s.config.IDFormat == "uid" {
		filter = fmt.Sprintf("(uid=%s)", username)
	} else {
		filter = fmt.Sprintf("(CN=%s)", username)
	}

	// Search for user attributes
	searchRequest := ldap.NewSearchRequest(
		s.config.BaseDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		filter,
		[]string{"cn", "sn", "uid", "mail", "ou"}, // Attributes to retrieve
		nil,
	)

	sr, err := l.Search(searchRequest)
	if err != nil {
		return nil, err
	}

	if len(sr.Entries) != 1 {
		return nil, fmt.Errorf("unexpected number of entries returned: %d", len(sr.Entries))
	}

	// Extract user information
	entry := sr.Entries[0]
	userInfo := &dto.UserInfo{
		Username: username,
	}

	// Get common name or fall back to username
	fullName := entry.GetAttributeValue("cn")
	if fullName == "" {
		fullName = username
	}
	userInfo.FullName = fullName

	// Get email or generate one
	email := entry.GetAttributeValue("mail")
	if email == "" {
		email = fmt.Sprintf("%s@example.com", username)
	}
	userInfo.Email = email

	// Get groups (ou attribute in this server)
	groups := entry.GetAttributeValues("ou")
	if len(groups) == 0 {
		groups = []string{"users"} // Default group
	}
	userInfo.Groups = groups

	return userInfo, nil
}
