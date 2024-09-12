from private_skypilot.sky import Task, Resources, Azure, launch, Storage, StoreType, StorageMode, down
from utils.add_store_with_retries import add_store_with_retries

storage = Storage(name="test-blob", mode=StorageMode.MOUNT)
add_store_with_retries(storage, StoreType.AZURE)

task = Task(run='python3 test_azure_job.py', workdir=".")
task.set_storage_mounts({
f'~/adviser_workdir/test_output': storage
})
task.set_resources(
    Resources(cloud=Azure(), instance_type='Standard_D2s_v3', region='eastus'))
# logger.info(f"Job {job_id} starts running")
launch(task, cluster_name="test-cluster", down=True)

