<div align="center">

  # DocHub UI

  <p>
    <img src="https://img.shields.io/badge/version-1.0.0-blue.svg" alt="Version">
    <img src="https://img.shields.io/badge/docker-ready-2496ED?logo=docker" alt="Docker">
    <img src="https://img.shields.io/badge/dochub-plugin-FF6B6B" alt="DocHub Plugin">
    <img src="https://img.shields.io/badge/license-Apache%202.0-green.svg" alt="Apache 2.0">
  </p>

  <h3>A visual interface for managing DocHub architecture.</h3>
  <p>This project enhances the efficiency of working with the 'DocHub' tool in Architecture as Code (AaC) projects. Directly editing .yaml files while consulting documentation can be cumbersome and inefficient. DocHub UI provides a streamlined interface for quick and effective interaction with the tool.</p>
</div>

---

## About The Project

This project is a user interface wrapper for **[DocHub](https://github.com/DocHubTeam/DocHub)** — a tool for describing software architecture as code.

### License and Attribution

- **Original DocHub Project:** Copyright (c) DocHubTeam, distributed under the Apache 2.0 License.
- **Modifications and New UI:** Copyright (c) [grigoryDeg], also distributed under the Apache 2.0 License.

The original DocHub source code is used in accordance with the terms of the Apache 2.0 License.

## Screenshots

| DocHub UI Interface | Rendered Architecture Example |
| :-----------------: | :---------------------------: |
| ![dochubUI_interface](assets/DochubUI_interface.png) | ![dochub_arch](assets/dochub_arch.svg) |

## Key Features

- **Architecture Management:** Work with component and container architectures defined in DocHub in real-time.
- **Configuration Editor:** Modify parameters quickly through an intuitive UI, eliminating the need for manual YAML/JSON editing.
- **DocHub Plugin Integration:** Designed to work seamlessly with DocHub plugins for IDEs.
- **Docker-First Deployment:** Run the entire application with a single command, ensuring a clean and isolated environment.

## Quick Start

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) (version 20.10+)
- [Docker Compose](https://docs.docker.com/compose/install/) (usually included with Docker Desktop)
- (Optional but Recommended) The `dochub` plugin for [VSCode](https://marketplace.visualstudio.com/items?itemName=eliostruyf.vscode-dochub) or [JetBrains IDEs](https://plugins.jetbrains.com/plugin/18518-dochub-architecture-as-code) to view the architecture locally.

### Running the Application

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/grigoryDeg/dochubUI.git
    cd dochubUI
    ```

2.  **Start with Docker Compose:**
    ```bash
    docker-compose up --build
    ```

3.  **Open your browser:**
    Navigate to [http://localhost:3000](http://localhost:3000)

> **Note:** Ensure your main DocHub server is [running](https://dochub.info/entities/docs/blank?dh-doc-id=dochub.deployment#plugin) or that the IDE plugin is active to render PlantUML diagrams locally.

### Getting Started (Local Workflow)

1.  **Review the DocHub deployment guide:**
   
    Official guide: https://dochub.info/entities/docs/blank?dh-doc-id=dochub.deployment#plugin

2. **Use the provided test data**
    
    For easy testing, the `test_data` folder in the project root contains:
    - `dochub_metamodel/`: Necessary scripts and templates for rendering your architecture to PlantUML.
    - `components.yaml`: A sample file defining the component architecture of a test project.
    - `contexts_app.yaml`: A sample file defining the container architecture of a test project.

3. **Verify the DocHub UI is running**
    - Open [http://localhost:3000](http://localhost:3000). The UI should load successfully. ![alt text](assets/image.png)

4. **Upload the sample files**
    - Click the upload button in the UI.
    - Upload `components.yaml` from the `test_data` folder. ![alt text](assets/image-1.png)
    - Upload `contexts_app.yaml` from the `test_data` folder. ![alt text](assets/image-2.png)
    - Close the upload window.

5. **Interact with the architecture via the UI**
    - View the contents of existing components. ![alt text](assets/image-3.png)
    - Add new components using the `+` button. ![alt text](assets/image-4.png)
    - Modify existing components. ![alt text](assets/image-5.png) ![alt text](assets/image-6.png)

6. **Apply and view changes**
    - After making changes, click the "reload" button to update the underlying architecture files.
    - Use the DocHub IDE plugin to see the updated architecture rendered, for example, as a PlantUML diagram. ![alt text](assets/image-7.svg)
