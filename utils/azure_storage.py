from azure.identity import DefaultAzureCredential, AzureCliCredential
from azure.storage.blob import BlobServiceClient
import os

def list_blobs_flat(blob_service_client: BlobServiceClient, container_name):
    container_client = blob_service_client.get_container_client(container=container_name)

    blob_list = container_client.list_blobs()
    return blob_list

def download_blob_to_file(blob_service_client: BlobServiceClient, container_name, blob_name, dir_name):
    blob_client = blob_service_client.get_blob_client(container=container_name, blob=blob_name)
    with open(file=os.path.join(rf"{dir_name}", blob_name), mode="wb") as sample_blob:
        download_stream = blob_client.download_blob()
        sample_blob.write(download_stream.readall())

def download_all_blobs(blob_service_client: BlobServiceClient, container_name, dir_name):
    blob_list = list_blobs_flat(blob_service_client, container_name)

    for blob in blob_list:
        download_blob_to_file(blob_service_client, container_name, blob.name, dir_name)