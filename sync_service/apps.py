from django.apps import AppConfig


class SyncServiceConfig(AppConfig):
    default_auto_field = 'django.db.models.BigAutoField'
    name = 'sync_service'
    verbose_name = 'Hedgehog Sync Service'
    
    def ready(self):
        # Minimal initialization - no circular imports
        pass