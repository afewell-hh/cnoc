"""
Clean URL configuration for sync service
"""

from django.urls import path
from .views import ProductionSyncView

app_name = 'sync_service'

urlpatterns = [
    # Production sync endpoint
    path('api/fabrics/<int:fabric_id>/gitops/sync/', ProductionSyncView.as_view(), name='production_sync'),
]