pipeline {
    agent any

    environment {
        DEPLOY_DIR   = "/opt/go-webapp"
        SERVICE_NAME = "go-webapp"
        GOPROXY      = "https://goproxy.cn,direct"
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Test') {
            steps {
                sh 'go test ./...'
            }
        }

        stage('Build') {
            steps {
                sh 'go build -o go-webapp .'
            }
        }

        stage('Deploy Binary') {
            steps {
                sh 'sudo cp go-webapp ${DEPLOY_DIR}/go-webapp'
                sh 'sudo chown jenkins:jenkins ${DEPLOY_DIR}/go-webapp'
                sh 'sudo systemctl restart ${SERVICE_NAME} || sudo systemctl start ${SERVICE_NAME}'
            }
        }

        stage('Verify') {
            steps {
                sh 'sleep 2'
                sh 'curl -fsS http://localhost:8082 | grep "Go WebApp"'
            }
        }
    }

    post {
        success {
            echo "Deployment succeeded. Service running at http://localhost:8080"
        }
        failure {
            echo "Pipeline failed. Check logs."
        }
    }
}
