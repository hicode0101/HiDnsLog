package services

import (
	"HiDnsServer/models"
	"fmt"
	"github.com/miekg/dns"
	"log"
	"net"
	"os"
	"strings"
	"testing"
)

func Test_client_demo(t *testing.T) {

	resolv_content := `
nameserver 8.8.8.8
nameserver 1.1.1.1
nameserver 223.5.5.5
`
	config, _ := dns.ClientConfigFromReader(strings.NewReader(resolv_content))

	//config, _ := dns.ClientConfigFromFile("/etc/resolv.conf")
	c := new(dns.Client)

	m := new(dns.Msg)
	//m.SetQuestion(dns.Fqdn(os.Args[1]), dns.TypeMX)
	m.SetQuestion("t.hicode.top.", dns.TypeA)
	m.RecursionDesired = true

	r, _, err := c.Exchange(m, net.JoinHostPort(config.Servers[0], config.Port))
	if r == nil {
		log.Fatalf("*** error: %s", err)
	}

	if r.Rcode != dns.RcodeSuccess {
		log.Fatalf(" *** invalid answer name %s after MX query for %s", os.Args[1], os.Args[1])
	}
	// Stuff must be in the answer section
	for _, a := range r.Answer {
		fmt.Printf("%v\n", a)
	}
}

func Test_Insert_Subdomain_demo(t *testing.T) {

	domainDns := new(models.DomainDns)
	domainDns.SubDomainName = "test1.hicode.top"
	domainDns.DnsType = dns.TypeA
	domainDns.TTL = 3600
	domainDns.TargetAddr = "127.0.0.1"
	DbDnsServicesS.SaveDomainDns(domainDns)
}

func Test_Insert_Subdomain_demo2(t *testing.T) {

	domainDns := new(models.DomainDns)
	domainDns.SubDomainName = "test2.hicode.top"
	domainDns.DnsType = dns.TypeA
	domainDns.TTL = 0
	domainDns.TargetAddr = "127.0.0.1"
	DbDnsServicesS.SaveDomainDns(domainDns)
}
