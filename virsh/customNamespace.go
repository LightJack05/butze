package virsh

// MetadataNamespace is the XML namespace of butze's domain metadata.
const (
	MetadataNamespace string = "https://lightjack.de/butze/virsh-metadata"
)

// MachineMetadata is butze's metadata, stored in a machine's domain XML.
type MachineMetadata struct {
	Image          string `xml:"image"`
	Generation     string `xml:"generation"`
	RootDiskSizeGB int    `xml:"rootDiskSizeGB"`
}
