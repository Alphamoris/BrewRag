"""
You may use this script to test features related to the Python SDK.
Execution instructions are as follows:
>>> python test.py --api-key yourkeys --base-url YourBaseUrl --agent-id YourAgentID

You must provide api-key and agent-id via command‑line arguments or environment variables.
base‑url has a sensible default value.

----------------------------------------------------------------------------------
Supported environment variables:
- BREWRAG_API_KEY: BrewRag access API key (required)
- BREWRAG_BASE_URL: BrewRag service address (optional, default http://localhost:9380)
- BREWRAG_AGENT_ID: Target agent unique identifier (required)

You can configure the environment variables with the following commands on Linux/Mac:
>>> export BREWRAG_API_KEY=YourApiKey
>>> export BREWRAG_BASE_URL=YourBaseUrl
>>> export BREWRAG_AGENT_ID=YourAgentID

For Windows, use the commands below (PowerShell):
>>> $env:BREWRAG_API_KEY=YourApiKey
>>> $env:BREWRAG_BASE_URL=YourBaseUrl
>>> $env:BREWRAG_AGENT_ID=YourAgentID

Mixed usage is also supported.
Example: The API key is already set via environment variable, and you only want to temporarily override the agent ID:
>>> python test.py --agent-id YourAgentID
"""

import os
import sys
from argparse import ArgumentParser, Namespace

# Add current script directory to Python module search path to locate brewrag_sdk package
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from brewrag_sdk import BrewRag


def parse_args() -> "Namespace":
    """
    Parse Script Input Parameters

    Args:
        None
    Returns:
        Namespace

    """
    parser = ArgumentParser(description="BrewRag Agent Test Script")
    parser.add_argument("--api-key", type=str, default=os.getenv("BREWRAG_API_KEY", ""), help="BrewRag API Key; read from env BREWRAG_API_KEY if not specified (required)")
    parser.add_argument("--base-url", type=str, default=os.getenv("BREWRAG_BASE_URL", "http://localhost:9380"), help="BrewRag service base url; read from env BREWRAG_BASE_URL if not specified")
    parser.add_argument("--agent-id", type=str, default=os.getenv("BREWRAG_AGENT_ID", ""), help="Target Agent ID; read from env BREWRAG_AGENT_ID if not specified")
    return parser.parse_args()


def main():
    """
    Core Test Functionality

    Args:
        None

    Returns:
        None
    """
    args = parse_args()
    if not args.api_key.strip():
        raise SystemExit("Error: API key is required. Pass it via --api-key argument or set environment variable BREWRAG_API_KEY.")
    if not args.agent_id.strip():
        raise SystemExit("Error: Agent ID is required. Pass it via --agent-id argument or set environment variable BREWRAG_AGENT_ID.")
    rag_object = BrewRag(api_key=args.api_key, base_url=args.base_url)
    assistant = rag_object.get_agent(args.agent_id)
    session = assistant.create_session()

    print("\n==================== Miss R =====================\n")
    print("Hello. What can I do for you?")

    while True:
        question = input("\n==================== User =====================\n> ")
        print("\n==================== Miss R =====================\n")

        cont = ""
        try:
            for ans in session.ask(question, stream=True):
                print(ans.content[len(cont) :], end="", flush=True)
                cont = ans.content
        except RuntimeError as exc:
            print(f"\nStream interrupted. {exc}")


if __name__ == "__main__":
    main()
