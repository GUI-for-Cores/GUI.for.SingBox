package network

import (
	"net"
)

type InterfaceAddress struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Family   string `json:"family"`
	Internal bool   `json:"internal"`
}

func (*Client) Interfaces() ([]string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	interfaceNames := make([]string, 0, len(interfaces))

	for _, inter := range interfaces {
		interfaceNames = append(interfaceNames, inter.Name)
	}

	return interfaceNames, nil
}

func (*Client) InterfaceAddresses() ([]InterfaceAddress, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	result := []InterfaceAddress{}

	for _, inter := range interfaces {
		if inter.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := inter.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			default:
				continue
			}
			family := "ipv6"
			if ip.To4() != nil {
				family = "ipv4"
			}
			result = append(result, InterfaceAddress{inter.Name, ip.String(), family, ip.IsLoopback()})
		}
	}

	return result, nil
}
