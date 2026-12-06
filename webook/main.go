package main

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/AlexLi-Dev/webook/ioc"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	_ "github.com/spf13/viper/remote"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
)

func main() {
	//InitViperRemote()
	//InitViper()
	//InitLogger()
	//viperWatchConfig()

	server, err := ioc.InitApp()
	if err != nil {
		log.Fatal(err)
	}
	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func InitViper() {
	// 配置文件的名字，但是不包含文件扩展名(.yaml,.xml等)
	viper.SetConfigName("dev")
	//配置文件等格式
	viper.SetConfigType("yaml")
	// 配置文件等路径
	viper.AddConfigPath("./config") // 当前工作目录下(可以设置多个)
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}
	fmt.Println(viper.Get("address"))

	//viper.New()// 可以单独自己创建一个

}

func InitViperV1() {
	cfile := pflag.String("config", "config/config.yaml", "指定配置文件路径")
	pflag.Parse()
	viper.SetConfigFile(*cfile)
}

func InitETCDReMote() {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"http://127.0.0.1:12379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("etcd connected successfully")
	defer cli.Close()
}

func InitViperRemote() {
	// etcd版本  etcd的地址  etcd保存数据的目录
	viper.SetConfigName("webook")
	viper.SetConfigType("yaml")
	err := viper.AddRemoteProvider("etcd3", "http://127.0.0.1:12379", "/webook")
	if err != nil {
		panic(err)
	}
	err = viper.ReadRemoteConfig()
	if err != nil {
		panic(err)
	}
}

func viperWatchConfig() {
	cfile := pflag.String("config", "config/dev.yaml", "指定配置文件路径")
	pflag.Parse()
	viper.SetConfigFile(*cfile)
	err := viper.ReadInConfig()
	if err != nil {

	}
	viper.WatchConfig() // 实时监听配置变更
	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("config file changed:", e.Name, e.Op.String())
	})
}

func InitLogger() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	zap.L().Info("之前的呢")
	zap.ReplaceGlobals(logger)
	zap.L().Info("hello 别乱搞", zap.String("hello", "world"))
	zap.L().Info("这是一个error", zap.Error(errors.New("这是一个error")), zap.Int64("id", 12), zap.Any("一个结构题", struct {
		Name string
		Age  int
	}{"李路通", 12}))
}
