# BrewRag Python SDK

Install from the source checkout:

```sh
pip install ./sdk/python
```

```python
import os
from brewrag_sdk import BrewRag

client = BrewRag(api_key=os.environ["BREWRAG_API_KEY"], base_url="http://localhost:9380")
print(client.list_datasets())
```

Create an API key in your running BrewRag instance. Existing clients must update their import and package names. The SDK preserves the dataset, document, chunk, chat and agent API architecture. See `hello_brewrag.py` and the SDK tests for further examples.
