package main

import (
	"context"
	"fmt"
	"log"

	"github.com/bndr/gojenkins"
)

func main1() {
	//连接jenkins实例
	jenkins := gojenkins.CreateJenkins(nil, "http://39.96.159.232:8080/", "admin", "123")
	// Provide CA certificate if server is using self-signed certificate
	// caCert, _ := ioutil.ReadFile("/tmp/ca.crt")
	// jenkins.Requester.CACert = caCert
	ctx := context.Background()
	_, err := jenkins.Init(ctx)

	if err != nil {
		log.Printf("连接Jenkins失败, %v\n", err)
		return
	}
	log.Println("Jenkins连接成功")

	nodes, _ := jenkins.GetAllNodes(ctx)


	//已使用动态slave
	for _, node := range nodes {

		//获取节点数据
		node.Poll(ctx)
		if ok, _ := node.IsOnline(ctx); ok {
			nodeName := node.GetName()
			log.Printf("Node %s is Online\n", nodeName)
		}
	}
	// 获取某个任务的所有构建信息
	jobName := "hao_test"
	builds, err := jenkins.GetAllBuildIds(ctx, jobName)

	if err != nil {
		panic(err)
	}

	for _, build := range builds {
		buildId := build.Number
		data, err := jenkins.GetBuild(ctx, jobName, buildId)
		if err != nil {
			panic(err)
		}

		if "SUCCESS" == data.GetResult() {

			fmt.Printf("Build %d succeeded\n", buildId)
		}
	}
	//获取某个任务的最后一次成功构建
	job, err := jenkins.GetJob(ctx, jobName)
	if err != nil {
		panic(err)
	}
	job.GetLastSuccessfulBuild(ctx)
	job.GetLastStableBuild(ctx)


	//新建创建一个流水线任务

	configString := `<?xml version='1.1' encoding='UTF-8'?>
	<flow-definition plugin="workflow-job@2.37">
	<actions/>
	<description></description>
	<keepDependencies>false</keepDependencies>
	<properties/>
	<definition class="org.jenkinsci.plugins.workflow.cps.CpsFlowDefinition" plugin="workflow-cps@2.80">
	<script>node {

		stage(&apos;Checkout&apos;) {
		echo &apos;Checkout&apos;
		//checkout scm
		checkout([$class: &apos;GitSCM&apos;, branches: [[name: &apos;*/master&apos;]], doGenerateSubmoduleConfigurations: false, extensions: [], submoduleCfg: [], userRemoteConfigs: [[url: &apos;https://github.com/hzde0128/hblog&apos;]]])
	}
	}</script>
	<sandbox>true</sandbox>
	</definition>
	<triggers/>
	<disabled>false</disabled>
	</flow-definition>`

	_, err = jenkins.CreateJob(configString, "hblog")
	if err != nil {
		log.Printf("创建任务失败, 错误信息：%v\n", err)
		return
	}
  log.Println("创建任务成功")


}
