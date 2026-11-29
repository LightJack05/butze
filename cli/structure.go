package cli

type CLI struct {
	Create                CreateCmd                `cmd:"" help:"Create a new machine."`
	Delete                DeleteCmd                `cmd:"" help:"Delete a machine."`
	Rebase                RebaseCmd                `cmd:"" help:"Rebase a machine onto a new base image."`
	Start                 StartCmd                 `cmd:"" help:"Start a machine that is currently shut down."`
	Stop                  StopCmd                  `cmd:"" help:"Stop a machine that is currently running."`
	ListImages            ListImagesCmd            `cmd:"" help:"List image configurations found."`
	ImageGenerations      ImageGenerationsCmd      `cmd:"" help:"List generations for an image found."`
	UpdateImage           UpdateImageCmd           `cmd:"" help:"Update an image and create a new generation."`
	DeleteImageGeneration DeleteImageGenerationCmd `cmd:"" help:"Deletes a generation of an image."`
}

type CreateCmd struct {
}

func (c *CreateCmd) Run() error {
	panic("not implemented")
}

type DeleteCmd struct {
}

func (c *DeleteCmd) Run() error {
	panic("not implemented")
}

type RebaseCmd struct {
}

func (c *RebaseCmd) Run() error {
	panic("not implemented")
}

type StartCmd struct {
}

func (c *StartCmd) Run() error {
	panic("not implemented")
}

type StopCmd struct {
}

func (c *StopCmd) Run() error {
	panic("not implemented")
}

type ListImagesCmd struct {
}

type ImageGenerationsCmd struct {
	Image string `arg:"" help:"The image to list generations for."`
}

type UpdateImageCmd struct {
	Quiet bool   `short:"q" help:"only output the final generation into stdout"`
	Image string `arg:"" help:"the image to build"`
}

type DeleteImageGenerationCmd struct {
	NoConfirm  bool   `help:"Do not ask for confirmation before deleting the generation."`
	All        bool   `help:"Delete all generations for this image."`
	Unused     bool   `help:"Currently not implemented. RESERVED: Will delete all unused generations of this image."`
	Image      string `arg:"" help:"The image to delete a generation for."`
	Generation string `arg:"" optional:"" help:"The generation to delete."`
}

