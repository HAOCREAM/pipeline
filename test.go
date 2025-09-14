package main

import (
	"fmt"
	"html"
	"log"
	"os"
)

func main() {
	jenkinsfileContent, err := os.ReadFile("./Jenkinsfile")
	if err != nil {
		fmt.Printf("Error reading Jenkinsfile: %v\n", err)
		return
	}
	escapedContent := html.EscapeString(string(jenkinsfileContent))
	configString := fmt.Sprintf(`<?xml version='1.1' encoding='UTF-8'?>
<flow-definition>
  <actions/>
  <description>Pipeline with embedded Jenkinsfile</description>
  <keepDependencies>false</keepDependencies>
  <properties/>
  <definition class="org.jenkinsci.plugins.workflow.cps.CpsFlowDefinition">
    <script>%s</script>
    <sandbox>true</sandbox>
  </definition>
  <triggers/>
  <disabled>false</disabled>
</flow-definition>`, escapedContent)
	_, err = jenkins.CreateJob(configString, "hblog")
	if err != nil {
		log.Printf("创建任务失败, 错误信息：%v\n", err)
		return
	}
	log.Println("创建任务成功")

}
