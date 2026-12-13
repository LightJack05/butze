package virsh

const (
	MetadataNamespace string = "https://lightjack.de/butze/virsh-metadata"
)

type MachineMetadata struct {
	Image      string `xml:"image"`
	Generation string `xml:"generation"`
}
