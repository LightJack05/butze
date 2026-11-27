package cli

import "github.com/LightJack05/butze/cli/commands"

type CLI struct {
	Create                CreateCmd                `cmd:"" help:"Create a new machine."`
	Delete                DeleteCmd                `cmd:"" help:"Delete a machine."`
	Rebase                RebaseCmd                `cmd:"" help:"Rebase a machine onto a new base image."`
	Start                 StartCmd                 `cmd:"" help:"Start a machine that is currently shut down."`
	Stop                  StopCmd                  `cmd:"" help:"Stop a machine that is currently running."`
	ListImages            ListImagesCmd            `cmd:"" help:"List images found in .config/butze/images/ ."`
	ImageGenerations      ImageGenerationsCmd      `cmd:"" help:"List generations for an image found in .local/share/butze/<image>/ ."`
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

func (c *ListImagesCmd) Run() error {
	return commands.ListImages()
}

type ImageGenerationsCmd struct {
}

func (c *ImageGenerationsCmd) Run() error {
	panic("not implemented")
}

type UpdateImageCmd struct {
}

func (c *UpdateImageCmd) Run() error {
	panic("not implemented")
}

type DeleteImageGenerationCmd struct {
}

func (c *DeleteImageGenerationCmd) Run() error {
	panic("not implemented")
}
