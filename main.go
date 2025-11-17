package main

import (
	"fmt"
	"strings"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/credentials"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/session"
	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/vefaas"
)

// Config holds the BytePlus FaaS configuration
type Config struct {
	Region            string
	AccessKey         string
	SecretKey         string
	VpcId             string
	SubnetId          string
	SecurityGroupId   string
	ContainerImageUrl string
	TLSProjectId      string
	TLSTopicId        string
}

// getConfig returns the configuration with credentials and VPC settings
func getConfig() *Config {
	return &Config{
		// Replace with your actual credentials and settings
		Region:            "ap-southeast-1",
		AccessKey:         "your-access-key", // Replace with your actual access key
		SecretKey:         "your-secret-key", // Replace with your actual secret key
		VpcId:             "vpc-xxxxx",       // Replace with your VPC ID
		SubnetId:          "subnet-xxxxx",    // Replace with your subnet ID
		SecurityGroupId:   "sg-xxxxx",        // Replace with your security group ID
		ContainerImageUrl: "your-image-url",  // Replace with your container image URL
		TLSProjectId:      "tls-project-id",  // Replace with your TLS project ID
		TLSTopicId:        "tls-topic-id",    // Replace with your TLS topic ID
	}
}

// createBPVefaasClient creates and returns a BytePlus VE FaaS client using the provided config
func createBPVefaasClient(config *Config) interface{} {
	// Create configuration with credentials
	bpConfig := byteplus.NewConfig().
		WithCredentials(credentials.NewStaticCredentials(config.AccessKey, config.SecretKey, "")).
		WithRegion(config.Region)

	// Create session
	s, err := session.NewSession(bpConfig)
	if err != nil {
		panic(fmt.Sprintf("Failed to create session: %v", err))
	}

	// Create and return BytePlus VE FaaS client
	return vefaas.New(s)
}

func main() {
	fmt.Println("=== BytePlus FaaS SDK v2 Examples ===")
	fmt.Println()

	// Get configuration
	config := getConfig()

	// Create BytePlus FaaS client
	client := createBPVefaasClient(config)

	// Example 1: Precache container image (one-time activity per image)
	fmt.Println("Precache Sandbox Image")
	customImageURL := config.ContainerImageUrl
	PrecacheSandboxImage(client, config, customImageURL)

	// Example 2: Create function with container image
	fmt.Println("Running Example 2: Create Function with Container Image")
	imageParams := ImageFunctionParams{
		FunctionName:   "test-go-sdk-function",
		ImageURL:       config.ContainerImageUrl,
		Command:        "./run.sh",
		InstanceType:   "", // leave blank for CPU instance and use `nvidia-tesla-l20`` for GPU instance type
		RequestTimeout: 300,
		ExclusiveMode:  true,
		EnableTLS:      true,
		TLSProjectId:   config.TLSProjectId,
		TLSTopicId:     config.TLSTopicId,
		EnableTOS:      true,
		TOSBucketName:  "win-test-bucket",
		TOSBucketPath:  "/",
		TOSEndpoint:    "http://tos-ap-southeast-1.ibytepluses.com",
		TOSMountPath:   "/mnt/tos",
		TOSAccessKey:   config.AccessKey,
		TOSSecretKey:   config.SecretKey,
	}
	CreateFunctionWithContainerImage(client, config, imageParams)

	// Example 3: List functions by IDs
	fmt.Println("Running Example 3: List Functions by IDs")
	functionIds := []string{"bgng7uov"} // Replace with actual function IDs
	ListFunctionsByIds(client, config, functionIds)

	fmt.Println("\n=== Run completed ===")
}

// ImageFunctionParams holds parameters for creating image-based functions
type ImageFunctionParams struct {
	FunctionName   string
	ImageURL       string
	Command        string
	InstanceType   string
	RequestTimeout int32
	ExclusiveMode  bool
	EnableTLS      bool
	TLSProjectId   string
	TLSTopicId     string
	EnableTOS      bool
	TOSBucketName  string
	TOSBucketPath  string
	TOSEndpoint    string
	TOSMountPath   string
	TOSAccessKey   string
	TOSSecretKey   string
}

// CreateFunctionWithContainerImage creates a microservice function using container image deployment with advanced features
func CreateFunctionWithContainerImage(client interface{}, config *Config, params ImageFunctionParams) {
	// Create function with container image configuration
	vefaasClient := client.(interface {
		CreateFunction(*vefaas.CreateFunctionInput) (*vefaas.CreateFunctionOutput, error)
	})

	// Prepare TLS config if enabled
	var tlsConfig *vefaas.TlsConfigForCreateFunctionInput
	if params.EnableTLS {
		tlsConfig = &vefaas.TlsConfigForCreateFunctionInput{
			EnableLog:    byteplus.Bool(true),
			TlsProjectId: byteplus.String(params.TLSProjectId),
			TlsTopicId:   byteplus.String(params.TLSTopicId),
		}
	}

	// Prepare TOS mount config if enabled
	var tosMountConfig *vefaas.TosMountConfigForCreateFunctionInput
	if params.EnableTOS {
		credentials := &vefaas.CredentialsForCreateFunctionInput{
			AccessKeyId:     byteplus.String(params.TOSAccessKey),
			SecretAccessKey: byteplus.String(params.TOSSecretKey),
		}

		mountPoint := &vefaas.MountPointForCreateFunctionInput{
			BucketName:     byteplus.String(params.TOSBucketName),
			BucketPath:     byteplus.String(params.TOSBucketPath),
			Endpoint:       byteplus.String(params.TOSEndpoint),
			LocalMountPath: byteplus.String(params.TOSMountPath),
		}

		tosMountConfig = &vefaas.TosMountConfigForCreateFunctionInput{
			Credentials: credentials,
			EnableTos:   byteplus.Bool(true),
			MountPoints: []*vefaas.MountPointForCreateFunctionInput{mountPoint},
		}
	}

	// Create function input with all configurations
	createInput := &vefaas.CreateFunctionInput{
		Name:           byteplus.String(params.FunctionName),
		Runtime:        byteplus.String("native/v1"), // Microservices only support native/v1
		SourceType:     byteplus.String("image"),     // Specify image deployment
		Source:         byteplus.String(params.ImageURL),
		Command:        byteplus.String(params.Command),
		InstanceType:   byteplus.String(params.InstanceType),
		RequestTimeout: byteplus.Int32(params.RequestTimeout),
		ExclusiveMode:  byteplus.Bool(params.ExclusiveMode),
		VpcConfig: &vefaas.VpcConfigForCreateFunctionInput{
			EnableVpc: byteplus.Bool(false),
		},
		CpuStrategy: byteplus.String("always"), // Microservices default to always allocate CPU
	}

	// Add optional configurations
	if tlsConfig != nil {
		createInput.TlsConfig = tlsConfig
	}
	if tosMountConfig != nil {
		createInput.TosMountConfig = tosMountConfig
	}

	resp, err := vefaasClient.CreateFunction(createInput)
	if err != nil {
		panic(fmt.Sprintf("Failed to create function with image: %v", err))
	}

	fmt.Println("Function with container image created successfully!")
	fmt.Printf("Response: %+v\n", resp)
}

// ListFunctions demonstrates how to list all functions in your BytePlus FaaS account
func ListFunctions(client interface{}, config *Config) {
	vefaasClient := client.(interface {
		ListFunctions(*vefaas.ListFunctionsInput) (*vefaas.ListFunctionsOutput, error)
	})
	resp, err := vefaasClient.ListFunctions(&vefaas.ListFunctionsInput{})

	if err != nil {
		panic(fmt.Sprintf("Failed to list functions: %v", err))
	}

	fmt.Println("=== BytePlus FaaS Functions List ===")
	if resp != nil {
		fmt.Printf("Response received successfully\n")
		fmt.Printf("Response details: %+v\n", resp)
	} else {
		fmt.Println("No response received.")
	}
}

// PrecacheSandboxImage precaches a container image for use in BytePlus FaaS functions
func PrecacheSandboxImage(client interface{}, config *Config, imageURL string) {
	vefaasClient := client.(interface {
		PrecacheSandboxImages(*vefaas.PrecacheSandboxImagesInput) (*vefaas.PrecacheSandboxImagesOutput, error)
	})

	resp, err := vefaasClient.PrecacheSandboxImages(&vefaas.PrecacheSandboxImagesInput{
		ImageUrls: []*string{byteplus.String(imageURL)},
	})

	if err != nil {
		// Check if the error is because the image is already precached
		errorMsg := err.Error()
		if strings.Contains(errorMsg, "sandbox image url already exist") {
			fmt.Printf("=== Sandbox Image Already Precached ===\n")
			fmt.Printf("Image URL: %s\n", imageURL)
			fmt.Println("The image is already precached and ready to use.")
			return
		}
		panic(fmt.Sprintf("Failed to precache sandbox image: %v", err))
	}

	fmt.Printf("=== Sandbox Image Precaching Started ===\n")
	fmt.Printf("Image URL: %s\n", imageURL)
	fmt.Printf("Response: %+v\n", resp)
	fmt.Println("Note: Precaching may take several minutes to complete.")
	fmt.Println("You can check the status using GetImageSyncStatus API.")
}

// ListFunctionsByIds demonstrates how to list functions filtered by function IDs
func ListFunctionsByIds(client interface{}, config *Config, functionIds []string) {
	vefaasClient := client.(interface {
		ListFunctions(*vefaas.ListFunctionsInput) (*vefaas.ListFunctionsOutput, error)
	})

	// Create filter for function IDs
	reqFilters := &vefaas.FilterForListFunctionsInput{
		Name:   byteplus.String("Ids"),
		Values: byteplus.StringSlice(functionIds),
	}

	resp, err := vefaasClient.ListFunctions(&vefaas.ListFunctionsInput{
		Filters: []*vefaas.FilterForListFunctionsInput{reqFilters},
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to list functions by IDs: %v", err))
	}

	fmt.Printf("=== BytePlus FaaS Functions Filtered by IDs: %v ===\n", functionIds)
	if resp != nil {
		fmt.Printf("Response received successfully\n")
		fmt.Printf("Response details: %+v\n", resp)
	} else {
		fmt.Println("No response received.")
	}
}
