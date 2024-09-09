from private_skypilot.sky import Task, Resources, Azure, launch, Storage, StoreType, StorageMode, down


# storage = Storage(name="test-blob", mode=StorageMode.MOUNT)
# storage.add_store(StoreType.AZURE)  # Transfers data from local to S3
task = Task(run='echo hello SkyPilot')
# if mount:
#     task.set_storage_mounts({
#     f'~/adviser_workdir/{mount}': Storage(source=f"s3://{bucket_name}/")
#     })
task.set_resources(
    Resources(cloud=Azure(), instance_type='Standard_D2s_v3', region='eastus'))
# logger.info(f"Job {job_id} starts running")
launch(task, cluster_name="test-cluster", down=True)

