# BytePlus FaaS SDK Go v2 Example

This project shows how to use the BytePlus Go SDK v2 to manage FaaS (Function Service) resources.

## Prerequisites
- Go 1.18+ installed
- BytePlus account with Function Service access
- Access Key and Secret Key
- Optional: TLS Project/Topic IDs, TOS bucket config, GPU instance type

## Setup
1) Open and edit `main.go`.
2) Update `getConfig()` with your Region, AccessKey, SecretKey, etc.
3) If needed, set TLS and TOS values inside the `imageParams` structure. If not needed, comment out those lines.

## Running Examples (toggle by commenting/uncommenting)
The `main.go` includes three examples labeled in comments:

1) Precache sandbox image (one-time per image)
   - Find the block starting with: `// Example 1: Precache container image (one-time activity per image)`
   - Uncomment the 3 lines inside that block:
     - `fmt.Println("Precache Sandbox Image")`
     - `customImageURL := "<your-image>"`
     - `PrecacheSandboxImage(client, config, customImageURL)`
   - Precache only needs to be done once per image. After it succeeds, comment it back out for subsequent runs.

2) Create function from container image
   - Find the block starting with: `// Example 2: Create function with container image`
   - Uncomment the block:
     - `fmt.Println("Running Example 2: Create Function with Container Image")`
     - `imageParams := ImageFunctionParams{ ... }` (fill in your values)
     - `CreateFunctionWithContainerImage(client, config, imageParams)`
   - Tip: Leave `InstanceType` blank for CPU or set a GPU type like `nvidia-tesla-l20`.

3) List functions by IDs
   - This is currently enabled by default at the end of `main()`:
     - `fmt.Println("Running Example 3: List Functions by IDs")`
     - `functionIds := []string{"<your-function-id>"}`
     - `ListFunctionsByIds(client, config, functionIds)`
   - To run Example 1 or 2 instead, comment out the List-by-IDs block while you test the other example.

Recommended: Run only one example at a time. Comment the other blocks to keep the output clear.

## Commands
- Build: `go build ./...`
- Run: `go run main.go`

## Security Notes
- Do not commit real credentials to version control.
- Prefer using environment variables or a secret manager.