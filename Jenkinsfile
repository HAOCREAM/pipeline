pipeline {
    agent{
        kubernetes {
            label 'jenkins-agent'
            yaml '''
---
apiVersion: v1
kind: Pod
metadata:
  labels:
    label: jenkins-agent
    name: jenkins-agent
spec:
  containers:
  - name: jnlp
    image: docker.m.daocloud.io/jenkins/inbound-agent:bookworm-jdk17
    imagePullPolicy: IfNotPresent
    resources:
      requests:
        memory: "512Mi"
        cpu: "500m"
      limits:
        memory: "1Gi"
        cpu: "1000m"
'''
        }
    }
    stages {
        stage('拉取代码') {
            steps {
                echo 'Building..'
            }
        }
        stage('构建') {
            steps {
                echo 'Building..'
            }
        }
        stage('测试') {
            steps {
                echo 'Testing..'
            }
        }
        stage('打包镜像并推送') {
            steps {
                echo 'Building..'
            }
        }
        stage('集群部署') {
            steps {
                echo 'Deploying..'
            }
        }
    }
}