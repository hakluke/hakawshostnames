package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

type AWSIPs struct {
	SyncToken  string        `json:"syncToken"`
	CreateDate string        `json:"createDate"`
	Prefixes   []interface{} `json:"prefixes"`
}

func main() {
	regionFlag := flag.String("region", "", "Comma-separated AWS regions to include (default: all regions)")
	flag.Parse()

	var response AWSIPs

	client := &http.Client{Timeout: 10 * time.Second}
	r, err := client.Get("https://ip-ranges.amazonaws.com/ip-ranges.json")
	if err != nil {
		log.Println("Error fetching ip ranges from AWS:", err)
		os.Exit(1)
	}
	defer r.Body.Close()
	err = json.NewDecoder(r.Body).Decode(&response)
	if err != nil {
		log.Println("Error decoding response:", err)
		os.Exit(1)
	}

	if err := writeHostnames(os.Stdout, response.Prefixes, parseRegions(*regionFlag)); err != nil {
		log.Println("Error writing hostnames:", err)
		os.Exit(1)
	}
}

// parseRegions splits a comma-separated region list. An empty value means all regions.
func parseRegions(value string) map[string]struct{} {
	regions := make(map[string]struct{})
	for _, part := range strings.Split(value, ",") {
		region := strings.TrimSpace(part)
		if region == "" {
			continue
		}
		regions[region] = struct{}{}
	}
	return regions
}

func regionAllowed(region string, filter map[string]struct{}) bool {
	if len(filter) == 0 {
		return true
	}
	_, ok := filter[region]
	return ok
}

// hostnameForIP returns the EC2 public DNS name for an IPv4 address in a region.
// us-east-1 uses compute-1.amazonaws.com; other regions use <region>.compute.amazonaws.com.
func hostnameForIP(ip, region string) string {
	ipString := strings.ReplaceAll(ip, ".", "-")
	if region == "us-east-1" {
		return fmt.Sprintf("ec2-%s.compute-1.amazonaws.com", ipString)
	}
	return fmt.Sprintf("ec2-%s.%s.compute.amazonaws.com", ipString, region)
}

func writeHostnames(out io.Writer, prefixes []interface{}, regions map[string]struct{}) error {
	w := bufio.NewWriter(out)
	for _, prefixInterface := range prefixes {
		prefix := prefixInterface.(map[string]interface{})
		region := prefix["region"].(string)
		if !regionAllowed(region, regions) {
			continue
		}

		// if !ok {
		// 	fmt.Println("not ok")
		// 	continue
		// }
		ips, err := ExpandCIDR(prefix["ip_prefix"].(string))
		if err != nil {
			log.Println("Error expanding CIDR:", err)
		}
		for _, ip := range ips {
			//example: ec2-35-180-0-1.eu-west-3.compute.amazonaws.com
			if _, err := fmt.Fprintln(w, hostnameForIP(ip, region)); err != nil {
				_ = w.Flush()
				return err
			}
		}
	}
	return w.Flush()
}

// Expands CIDR notation to a slice of IP address strings
func ExpandCIDR(cidr string) ([]string, error) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}

	var ips []string
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); inc(ip) {
		ips = append(ips, ip.String())
	}

	// remove network address and broadcast address
	lenIPs := len(ips)
	switch {
	case lenIPs < 2:
		return ips, nil

	default:
		return ips[1 : len(ips)-1], nil
	}
}

func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}
