# HOSS Troubleshooting Runbook

**Status**: Production Operational Runbook  
**Component**: CNOC HOSS Infrastructure  
**Severity**: P0-P3 Issue Resolution  
**Last Updated**: 2025-08-26  

## Overview

This runbook provides step-by-step troubleshooting procedures for common HOSS (Hedgehog Operating System Stack) issues, from boot problems to runtime component failures. Each section includes diagnostic steps, resolution procedures, and escalation paths.

## Troubleshooting Framework

### Severity Levels

| Level | Description | Response Time | Escalation |
|-------|-------------|---------------|------------|
| P0 | Complete system outage | 15 minutes | Immediate |
| P1 | Major functionality impacted | 2 hours | Within 30 minutes |
| P2 | Minor functionality impacted | 8 hours | Within 4 hours |
| P3 | Cosmetic or documentation issue | 72 hours | Next business day |

### Diagnostic Approach

1. **Identify**: Determine the specific issue and impact
2. **Isolate**: Narrow down the root cause
3. **Analyze**: Examine logs, metrics, and system state
4. **Resolve**: Apply appropriate fix or workaround
5. **Verify**: Confirm resolution and prevent regression
6. **Document**: Record findings and update procedures

## Boot and Installation Issues

### Issue: HOSS ISO Won't Boot

**Symptoms**
- System doesn't boot from ISO
- Boot menu doesn't appear
- Error messages during boot process

**Diagnostic Steps**
```bash
# Check ISO integrity
sha256sum hoss-enterprise-v1.0.iso
# Compare with published checksum

# Verify boot media
# For USB drives:
sudo fdisk -l /dev/sdX  # Replace X with your drive
# Ensure proper partition table and boot flags

# Check BIOS/UEFI settings
# - Secure Boot (may need to be disabled)
# - Boot order (USB/DVD priority)
# - Legacy/UEFI mode compatibility
```

**Resolution Steps**

1. **Verify ISO integrity**
   ```bash
   # Re-download or rebuild ISO if checksum mismatch
   cnocfab build iso --config hoss-config.yaml --output hoss-new.iso
   ```

2. **Recreate boot media**
   ```bash
   # For Linux systems
   sudo dd if=hoss-enterprise-v1.0.iso of=/dev/sdX bs=4M status=progress
   sync
   
   # For Windows systems - use Rufus or similar tool
   # Ensure DD mode, not ISO mode
   ```

3. **BIOS/UEFI configuration**
   - Disable Secure Boot temporarily
   - Set USB/DVD as first boot device
   - Try both Legacy and UEFI boot modes

**Escalation**: Contact infrastructure team if hardware incompatibility suspected.

### Issue: Installation Hangs or Fails

**Symptoms**
- Installation stops at specific percentage
- Timeout errors during component installation
- Disk space or permission errors

**Diagnostic Steps**
```bash
# Check available disk space (during installation)
df -h

# Monitor installation logs
tail -f /var/log/installer.log
tail -f /var/log/k3s-install.log

# Check system resources
free -h
top
iostat 1
```

**Resolution Steps**

1. **Insufficient disk space**
   ```bash
   # Check minimum requirements (50GB+ recommended)
   # Clean temporary files if possible
   sudo apt clean
   sudo rm -rf /tmp/*
   ```

2. **Network connectivity issues**
   ```bash
   # Test network connectivity
   ping -c 4 8.8.8.8
   wget -O /dev/null http://k8s.io/
   
   # Configure proxy if needed
   export HTTP_PROXY=http://proxy.company.com:8080
   export HTTPS_PROXY=http://proxy.company.com:8080
   ```

3. **Component download failures**
   ```bash
   # Use air-gapped installation if connectivity is limited
   # Or specify alternative registry
   cnocfab config set registry.url registry.company.com
   ```

**Escalation**: Infrastructure team if persistent hardware issues.

## Kubernetes Cluster Issues

### Issue: Nodes Not Joining Cluster

**Symptoms**
- `kubectl get nodes` shows missing nodes
- Join process fails with timeout or certificate errors
- Network connectivity between nodes

**Diagnostic Steps**
```bash
# On control plane node
sudo k3s token list
sudo systemctl status k3s

# On worker node
sudo systemctl status k3s-agent
sudo journalctl -u k3s-agent -f

# Network connectivity test
ping <control-plane-ip>
telnet <control-plane-ip> 6443
```

**Resolution Steps**

1. **Regenerate join tokens**
   ```bash
   # On control plane
   sudo k3s token create --ttl 24h --print-join-command
   
   # Use new token on worker nodes
   sudo systemctl stop k3s-agent
   sudo k3s agent --server https://<control-ip>:6443 --token <new-token>
   ```

2. **Fix network connectivity**
   ```bash
   # Check firewall rules
   sudo ufw status
   sudo iptables -L
   
   # Ensure required ports are open
   # 6443/tcp - Kubernetes API server
   # 10250/tcp - Kubelet API
   # 2379-2380/tcp - etcd (control plane only)
   
   # Test port connectivity
   nc -zv <control-ip> 6443
   ```

3. **Certificate issues**
   ```bash
   # Clean up old certificates
   sudo systemctl stop k3s-agent
   sudo rm -rf /var/lib/rancher/k3s/agent
   sudo systemctl start k3s-agent
   ```

**Escalation**: Kubernetes specialist if persistent cluster formation issues.

### Issue: Pod Scheduling Failures

**Symptoms**
- Pods stuck in Pending state
- Events show scheduling errors
- Resource constraints or node affinity issues

**Diagnostic Steps**
```bash
# Check pod events
kubectl describe pod <pod-name> -n <namespace>

# Check node resources
kubectl top nodes
kubectl describe nodes

# Check resource quotas
kubectl get resourcequota --all-namespaces
kubectl describe resourcequota -n <namespace>
```

**Resolution Steps**

1. **Resource constraints**
   ```bash
   # Scale cluster if needed
   # Add more worker nodes or increase node resources
   
   # Adjust resource requests/limits
   kubectl edit deployment <deployment-name> -n <namespace>
   
   # Check for resource leaks
   kubectl top pods --all-namespaces --sort-by=cpu
   kubectl top pods --all-namespaces --sort-by=memory
   ```

2. **Node affinity/taints**
   ```bash
   # Check node taints
   kubectl describe nodes | grep -A 3 Taints
   
   # Remove problematic taints
   kubectl taint nodes <node-name> <taint-key>-
   
   # Add tolerations to pod spec
   tolerations:
   - key: "<taint-key>"
     operator: "Equal"
     value: "<taint-value>"
     effect: "NoSchedule"
   ```

3. **Storage issues**
   ```bash
   # Check storage classes
   kubectl get storageclass
   
   # Check PV availability
   kubectl get pv
   
   # Check PVC status
   kubectl get pvc --all-namespaces
   ```

**Escalation**: Platform team for resource planning and cluster scaling.

## Component-Specific Issues

### Issue: ArgoCD Not Accessible

**Symptoms**
- ArgoCD UI returns 502/503 errors
- ArgoCD server pods not running
- SSL/TLS certificate errors

**Diagnostic Steps**
```bash
# Check ArgoCD pods
kubectl get pods -n argocd

# Check ArgoCD server logs
kubectl logs deployment/argocd-server -n argocd

# Check ArgoCD services
kubectl get svc -n argocd

# Test internal connectivity
kubectl exec -it deployment/argocd-server -n argocd -- curl http://localhost:8080/healthz
```

**Resolution Steps**

1. **Pod startup issues**
   ```bash
   # Restart ArgoCD components
   kubectl rollout restart deployment/argocd-server -n argocd
   kubectl rollout restart deployment/argocd-repo-server -n argocd
   kubectl rollout restart deployment/argocd-application-controller -n argocd
   
   # Check resource constraints
   kubectl describe pod -l app.kubernetes.io/name=argocd-server -n argocd
   ```

2. **Certificate issues**
   ```bash
   # Check certificate status
   kubectl get certificates -n argocd
   kubectl describe certificate argocd-server-tls -n argocd
   
   # Regenerate certificates
   kubectl delete certificate argocd-server-tls -n argocd
   # Certificate will be automatically recreated by cert-manager
   ```

3. **Configuration issues**
   ```bash
   # Check ArgoCD configuration
   kubectl get configmap argocd-cm -n argocd -o yaml
   
   # Reset to default configuration
   kubectl delete configmap argocd-cm -n argocd
   kubectl rollout restart deployment/argocd-server -n argocd
   ```

**Escalation**: GitOps specialist for complex ArgoCD configuration issues.

### Issue: Prometheus Metrics Missing

**Symptoms**
- Grafana dashboards show no data
- Prometheus targets down
- High memory usage in Prometheus pods

**Diagnostic Steps**
```bash
# Check Prometheus pods
kubectl get pods -n monitoring

# Check Prometheus configuration
kubectl get configmap prometheus-server-config -n monitoring -o yaml

# Check service discovery
kubectl exec -it deployment/prometheus-server -n monitoring -- \
  wget -qO- http://localhost:9090/api/v1/targets

# Check memory usage
kubectl top pods -n monitoring
```

**Resolution Steps**

1. **Target connectivity issues**
   ```bash
   # Check service endpoints
   kubectl get endpoints -n monitoring
   
   # Verify network policies
   kubectl get networkpolicy -n monitoring
   
   # Test connectivity from Prometheus pod
   kubectl exec -it deployment/prometheus-server -n monitoring -- \
     nc -zv <target-service> <target-port>
   ```

2. **Memory issues**
   ```bash
   # Increase Prometheus memory limits
   kubectl patch deployment prometheus-server -n monitoring -p \
     '{"spec":{"template":{"spec":{"containers":[{"name":"prometheus-server","resources":{"limits":{"memory":"4Gi"}}}]}}}}'
   
   # Adjust retention period
   kubectl patch deployment prometheus-server -n monitoring -p \
     '{"spec":{"template":{"spec":{"containers":[{"name":"prometheus-server","args":["--storage.tsdb.retention.time=15d"]}]}}}}'
   ```

3. **Configuration reload**
   ```bash
   # Force configuration reload
   kubectl exec -it deployment/prometheus-server -n monitoring -- \
     wget -qO- --post-data='' http://localhost:9090/-/reload
   ```

**Escalation**: Monitoring specialist for advanced Prometheus configuration.

### Issue: Storage Problems

**Symptoms**
- Persistent volumes not mounting
- Out of disk space errors
- Storage class provisioning failures

**Diagnostic Steps**
```bash
# Check storage classes
kubectl get storageclass

# Check persistent volumes
kubectl get pv

# Check persistent volume claims
kubectl get pvc --all-namespaces

# Check storage driver logs
kubectl logs -n longhorn-system deployment/longhorn-driver-deployer
```

**Resolution Steps**

1. **Provisioning failures**
   ```bash
   # Check storage provider health
   kubectl get pods -n longhorn-system
   
   # Restart storage controllers
   kubectl rollout restart deployment/longhorn-manager -n longhorn-system
   kubectl rollout restart daemonset/longhorn-manager -n longhorn-system
   ```

2. **Disk space issues**
   ```bash
   # Check node disk usage
   kubectl get nodes -o custom-columns=NAME:.metadata.name,DISK:.status.capacity.ephemeral-storage
   
   # Clean up unused volumes
   kubectl get pv | grep Released
   kubectl patch pv <pv-name> -p '{"spec":{"persistentVolumeReclaimPolicy":"Delete"}}'
   ```

3. **Mount failures**
   ```bash
   # Check filesystem issues on nodes
   kubectl exec -it <pod-name> -- df -h
   
   # Recreate PVC if corrupted
   kubectl delete pvc <pvc-name> -n <namespace>
   # Redeploy application to recreate PVC
   ```

**Escalation**: Storage specialist for complex storage infrastructure issues.

## Network and Connectivity Issues

### Issue: Service Discovery Not Working

**Symptoms**
- Services not accessible by name
- DNS resolution failures
- Cross-namespace communication issues

**Diagnostic Steps**
```bash
# Check CoreDNS pods
kubectl get pods -n kube-system | grep coredns

# Test DNS resolution
kubectl run -it --rm debug --image=busybox --restart=Never -- nslookup kubernetes.default

# Check service endpoints
kubectl get endpoints <service-name> -n <namespace>

# Test service connectivity
kubectl exec -it <pod-name> -- nc -zv <service-name> <port>
```

**Resolution Steps**

1. **CoreDNS issues**
   ```bash
   # Restart CoreDNS
   kubectl rollout restart deployment/coredns -n kube-system
   
   # Check CoreDNS configuration
   kubectl get configmap coredns -n kube-system -o yaml
   
   # Verify DNS endpoints
   kubectl get endpoints kube-dns -n kube-system
   ```

2. **Network policies**
   ```bash
   # Check network policies
   kubectl get networkpolicy --all-namespaces
   
   # Temporarily disable network policies for testing
   kubectl label namespace <namespace> network-policy-
   
   # Test connectivity and re-enable if needed
   kubectl label namespace <namespace> network-policy=enabled
   ```

3. **Service configuration**
   ```bash
   # Verify service selector matches pod labels
   kubectl get service <service-name> -o yaml
   kubectl get pods -l <selector> -n <namespace>
   
   # Check endpoint creation
   kubectl describe endpoints <service-name> -n <namespace>
   ```

**Escalation**: Network specialist for complex networking issues.

### Issue: Ingress Not Working

**Symptoms**
- External services not accessible
- SSL certificate errors
- 404 errors from ingress controller

**Diagnostic Steps**
```bash
# Check ingress controller pods
kubectl get pods -n ingress-nginx

# Check ingress resources
kubectl get ingress --all-namespaces

# Check ingress controller logs
kubectl logs deployment/ingress-nginx-controller -n ingress-nginx

# Test from ingress controller
kubectl exec -it deployment/ingress-nginx-controller -n ingress-nginx -- \
  curl -H "Host: <hostname>" http://localhost/<path>
```

**Resolution Steps**

1. **Ingress controller issues**
   ```bash
   # Restart ingress controller
   kubectl rollout restart deployment/ingress-nginx-controller -n ingress-nginx
   
   # Check controller configuration
   kubectl get configmap ingress-nginx-controller -n ingress-nginx -o yaml
   ```

2. **Certificate issues**
   ```bash
   # Check certificate status
   kubectl get certificates --all-namespaces
   
   # Force certificate renewal
   kubectl delete certificate <cert-name> -n <namespace>
   
   # Check cert-manager logs
   kubectl logs deployment/cert-manager -n cert-manager
   ```

3. **DNS and routing**
   ```bash
   # Verify external DNS resolution
   nslookup <hostname>
   
   # Check load balancer status
   kubectl get svc ingress-nginx-controller -n ingress-nginx
   
   # Verify ingress paths
   kubectl describe ingress <ingress-name> -n <namespace>
   ```

**Escalation**: Platform team for load balancer and external connectivity issues.

## Security and Authentication Issues

### Issue: RBAC Permission Denied

**Symptoms**
- "User cannot perform operation" errors
- Authentication failures
- Service account permission issues

**Diagnostic Steps**
```bash
# Check current user permissions
kubectl auth can-i <verb> <resource>
kubectl auth can-i create pods --as=<username>

# Check role bindings
kubectl get rolebindings,clusterrolebindings --all-namespaces | grep <username>

# Check service account tokens
kubectl get serviceaccounts -n <namespace>
kubectl describe serviceaccount <sa-name> -n <namespace>
```

**Resolution Steps**

1. **User permissions**
   ```bash
   # Add user to appropriate role
   kubectl create rolebinding <binding-name> \
     --clusterrole=<role-name> \
     --user=<username> \
     --namespace=<namespace>
   
   # Or create cluster role binding
   kubectl create clusterrolebinding <binding-name> \
     --clusterrole=<role-name> \
     --user=<username>
   ```

2. **Service account issues**
   ```bash
   # Recreate service account token
   kubectl delete secret <sa-token-secret>
   kubectl get serviceaccount <sa-name> -o yaml
   
   # Create new role binding for service account
   kubectl create rolebinding <binding-name> \
     --clusterrole=<role-name> \
     --serviceaccount=<namespace>:<sa-name> \
     --namespace=<namespace>
   ```

3. **Enterprise authentication**
   ```bash
   # Check LDAP/OIDC configuration
   kubectl get configmap enterprise-auth-config -n kube-system -o yaml
   
   # Test authentication provider
   cnocfab enterprise auth --provider ldap --test
   ```

**Escalation**: Security team for enterprise authentication issues.

## Performance and Resource Issues

### Issue: High Resource Usage

**Symptoms**
- Slow response times
- Pod evictions due to resource pressure
- Node becomes unresponsive

**Diagnostic Steps**
```bash
# Check resource usage
kubectl top nodes
kubectl top pods --all-namespaces --sort-by=cpu
kubectl top pods --all-namespaces --sort-by=memory

# Check node conditions
kubectl describe nodes

# Check system processes
kubectl exec -it <node-name> -- top
kubectl exec -it <node-name> -- iostat 1 5
```

**Resolution Steps**

1. **Identify resource-intensive workloads**
   ```bash
   # Scale down non-critical workloads
   kubectl scale deployment <deployment-name> --replicas=1 -n <namespace>
   
   # Adjust resource limits
   kubectl patch deployment <deployment-name> -n <namespace> -p \
     '{"spec":{"template":{"spec":{"containers":[{"name":"<container>","resources":{"limits":{"cpu":"500m","memory":"1Gi"}}}]}}}}'
   ```

2. **Node resource management**
   ```bash
   # Drain node for maintenance
   kubectl drain <node-name> --ignore-daemonsets --delete-local-data
   
   # Add more nodes to cluster
   # (Use HOSS ISO to boot additional nodes)
   
   # Uncordon node after maintenance
   kubectl uncordon <node-name>
   ```

3. **Optimize cluster configuration**
   ```bash
   # Enable cluster autoscaler (if supported)
   # Configure horizontal pod autoscaler
   kubectl autoscale deployment <deployment-name> --cpu-percent=70 --min=2 --max=10
   ```

**Escalation**: Infrastructure team for cluster scaling and resource planning.

## Data and Backup Issues

### Issue: Backup Failures

**Symptoms**
- Scheduled backups not running
- Backup validation failures
- Cannot restore from backup

**Diagnostic Steps**
```bash
# Check backup job status
cnocfab admin backup --type config --dry-run

# Check available backups
ls -la /var/lib/hoss/backups/

# Validate backup integrity
cnocfab admin backup validate --backup <backup-file>

# Check backup logs
kubectl logs job/backup-config -n hoss-system
```

**Resolution Steps**

1. **Backup job failures**
   ```bash
   # Manually run backup
   cnocfab admin backup --type full --output manual-backup-$(date +%Y%m%d).tar.gz
   
   # Fix backup permissions
   sudo chown -R hoss:hoss /var/lib/hoss/backups/
   sudo chmod 750 /var/lib/hoss/backups/
   ```

2. **Storage space issues**
   ```bash
   # Clean old backups
   find /var/lib/hoss/backups/ -type f -mtime +30 -delete
   
   # Configure backup retention
   cnocfab config set backup.retention_days 14
   ```

3. **Restore issues**
   ```bash
   # Test restore in dry-run mode
   cnocfab admin restore --backup <backup-file> --dry-run
   
   # Partial restore if full restore fails
   cnocfab admin restore --backup <backup-file> --namespace <specific-namespace>
   ```

**Escalation**: Data management team for complex backup/restore scenarios.

## Escalation Procedures

### Internal Escalation Path

1. **Level 1**: Operations team (initial response)
2. **Level 2**: Platform engineers (complex technical issues)
3. **Level 3**: Architects and specialists (design-level problems)
4. **Level 4**: Vendor support (product defects)

### External Support

#### Kubernetes Support
- **Community**: Kubernetes Slack, GitHub issues
- **Commercial**: Rancher support for K3s issues
- **Documentation**: https://kubernetes.io/docs/

#### Component Support
- **ArgoCD**: https://github.com/argoproj/argo-cd/issues
- **Prometheus**: https://github.com/prometheus/prometheus/issues
- **Grafana**: https://community.grafana.com/

### Emergency Contacts

```yaml
contacts:
  infrastructure_team:
    email: "infrastructure@company.com"
    slack: "#infrastructure"
    phone: "+1-555-0123"
  
  security_team:
    email: "security@company.com"
    slack: "#security"
    phone: "+1-555-0124"
  
  platform_team:
    email: "platform@company.com"
    slack: "#platform"
    phone: "+1-555-0125"
```

## Prevention and Maintenance

### Regular Health Checks

```bash
# Daily health check script
#!/bin/bash
cnocfab health --comprehensive > /var/log/hoss/daily-health-$(date +%Y%m%d).log

# Weekly maintenance
cnocfab admin backup --type full
kubectl get events --all-namespaces --sort-by='.lastTimestamp'
```

### Monitoring and Alerting

```yaml
# Key metrics to monitor
alerts:
  - name: NodeDown
    condition: up{job="node-exporter"} == 0
    severity: critical
  
  - name: PodCrashLooping
    condition: rate(kube_pod_container_status_restarts_total[5m]) > 0
    severity: warning
  
  - name: DiskSpaceHigh
    condition: (1 - node_filesystem_avail_bytes / node_filesystem_size_bytes) > 0.85
    severity: warning
```

### Documentation Updates

After resolving issues:
1. Update this runbook with new procedures
2. Create knowledge base articles for recurring issues
3. Update monitoring alerts based on patterns
4. Review and improve preventive measures

---

**Related Documentation**:
- [HOSS Architecture](/docs/02-architecture/hoss-bootable-iso-architecture.md)
- [Deployment Procedures](/docs/03-operations/hoss-deployment-procedures.md)
- [CNOCFAB CLI Reference](/docs/01-specifications/api-contracts/cnocfab-cli-specification.md)
- [Security Procedures](/docs/03-operations/runbooks/hoss-security-procedures.md)