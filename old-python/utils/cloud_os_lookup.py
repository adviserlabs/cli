"""
Lookup table for cloud OS images.
This allows users to specify a friendly name rather than an AMI ID.
"""

# Map of OS descriptions to instance IDs
OS_LOOKUP_TABLE = [
    { "cloud": "aws", "description": "Ubuntu 24.04 64-bit x86 (us-west-2)",        "image_id": "ami-075686beab831bb7f" },
    { "cloud": "aws", "description": "Ubuntu 22.04 64-bit x86 (us-west-2)",        "image_id": "ami-03f8acd418785369b" },

    { "cloud": "aws", "description": "Ubuntu 24.04 64-bit arm64 (us-west-2)",      "image_id": "ami-0e8c824f386e1de06" },
    { "cloud": "aws", "description": "Ubuntu 22.04 64-bit arm64 (us-west-2)",      "image_id": "ami-0c20e64d47163c02d" },

    { "cloud": "aws", "description": "Debian 12 (HVM) 64-bit x86 (us-west-2)",     "image_id": "ami-03420506796dd6873" },
    { "cloud": "aws", "description": "Debian 12 (HVM) 64-bit arm64 (us-west-2)",   "image_id": "ami-01e873d494ab8d011" },

    { "cloud": "gcp", "description": "Ubuntu 24.04 LTS",               "image_id": "ubuntu-2404-lts" },
    { "cloud": "gcp", "description": "Debian 12 Bookworm (2024-04)",   "image_id": "debian-12-bookworm-v20240415" },

    # Add more entries as needed
]

def fuzzy_search_os(query, cloud=None):
    """
    Perform a fuzzy search on the OS lookup table.
    Returns a list of matching entries.
    
    Args:
        query (str): The search query
        cloud (str, optional): Filter results by cloud provider
        
    Returns:
        list: List of matching entries
    """
    query = query.lower()
    matches = []
    
    for entry in OS_LOOKUP_TABLE:
        # Skip entries that don't match the cloud filter if provided
        if cloud and entry["cloud"].lower() != cloud.lower():
            continue
            
        # Check if query is a substring of the description
        if query in entry["description"].lower():
            matches.append(entry)
            
    return matches
